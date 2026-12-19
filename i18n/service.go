// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	// DefaultSliceID is the native AppStore slice ID used by New when
	// Options.SliceID is zero. Slice IDs must be unique per App lifetime.
	DefaultSliceID uint64 = 0x4931384E00000001
	// DefaultSliceName is the diagnostic slice name used when
	// Options.SliceName is empty.
	DefaultSliceName = "i18n"
	// LocaleKey is the native AppStore field key that stores the active
	// canonical locale string inside the service slice.
	LocaleKey uint64 = 1
)

// MissingPolicy selects the fallback text returned when a message key is
// absent from every catalog in the fallback chain.
type MissingPolicy uint8

const (
	// MissingReturnKey returns the requested message key (zero value default).
	MissingReturnKey MissingPolicy = iota
	// MissingReturnEmpty returns an empty string.
	MissingReturnEmpty
)

// String returns the policy name.
func (p MissingPolicy) String() string {
	switch p {
	case MissingReturnKey:
		return "return-key"
	case MissingReturnEmpty:
		return "return-empty"
	default:
		return fmt.Sprintf("policy(%d)", uint8(p))
	}
}

// MissingKeyError is the deterministic diagnostic returned by Translate and
// TranslatePlural when a key is absent from every fallback catalog. Unwrap
// returns ErrMissingKey.
type MissingKeyError struct {
	Key          string
	Category     PluralCategory // empty for Translate; selected category for TranslatePlural
	Locale       Locale         // active canonical locale
	Tried        []Locale       // deterministic fallback chain, active chain then default chain
	Policy       MissingPolicy
	FallbackText string
}

// Error implements error.
func (e *MissingKeyError) Error() string {
	if e == nil {
		return "<nil>"
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "i18n: missing message key %q", e.Key)
	if e.Category != "" {
		fmt.Fprintf(&builder, " (category %q)", e.Category)
	}
	fmt.Fprintf(&builder, " for locale %q; tried [", e.Locale)
	for index, locale := range e.Tried {
		if index != 0 {
			builder.WriteString(", ")
		}
		builder.WriteString(string(locale))
	}
	builder.WriteString("]; fallback ")
	fmt.Fprintf(&builder, "%q", e.FallbackText)
	return builder.String()
}

// Unwrap returns ErrMissingKey.
func (e *MissingKeyError) Unwrap() error { return ErrMissingKey }

// Options configures a Service. DefaultLocale is required; every other field
// has a deterministic default (InitialLocale defaults to DefaultLocale,
// Missing to MissingReturnKey).
type Options struct {
	DefaultLocale string
	InitialLocale string
	Missing       MissingPolicy
	// PluralRules maps canonical locale tags or language tags (for example
	// "en", "zh", "ru") to custom cardinal rules. Custom rules take precedence
	// over built-in en/zh rules along the fallback chain.
	PluralRules map[string]PluralRule
	// NumberFormat and DateFormat override the built-in stdlib formatters.
	NumberFormat NumberFormatFunc
	DateFormat   DateFormatFunc
	// SliceID overrides DefaultSliceID; zero selects DefaultSliceID.
	SliceID uint64
	// SliceName overrides DefaultSliceName; empty selects DefaultSliceName.
	SliceName string
}

// Service is a locale-aware message catalog and formatting service whose
// active locale lives in one application-scoped native AppStore slice. It is
// owned per App. Translation/locale/format/watch/bind/catalog methods are
// owner-thread confined. The zero value is invalid; obtain a Service from New.
type Service struct {
	store   *wenyi.StoreAPI
	slice   wenyi.StoreSlice
	sliceID uint64

	defaultLocale Locale
	missing       MissingPolicy
	pluralRules   map[Locale]PluralRule
	numberFormat  NumberFormatFunc
	dateFormat    DateFormatFunc

	catalogsMu sync.RWMutex
	catalogs   map[Locale]map[string]string

	closed  atomic.Bool
	closeMu sync.Mutex
}

// New creates an i18n Service, validates options, registers the
// application-scoped native slice with a "locale" string field and commits
// the initial canonical locale through one native transaction. On failure no
// slice is left behind.
func New(app *wenyi.App, opts Options) (*Service, error) {
	defaultLocale, err := ParseLocale(opts.DefaultLocale)
	if err != nil {
		return nil, fmt.Errorf("%w: default locale: %w", ErrInvalidOption, err)
	}
	initialLocale := defaultLocale
	if opts.InitialLocale != "" {
		parsed, err := ParseLocale(opts.InitialLocale)
		if err != nil {
			return nil, fmt.Errorf("%w: initial locale: %w", ErrInvalidOption, err)
		}
		initialLocale = parsed
	}
	if opts.Missing != MissingReturnKey && opts.Missing != MissingReturnEmpty {
		return nil, fmt.Errorf("%w: unknown missing policy %d", ErrInvalidOption, opts.Missing)
	}
	pluralRules := make(map[Locale]PluralRule)
	if opts.PluralRules != nil {
		rawKeys := make([]string, 0, len(opts.PluralRules))
		for key := range opts.PluralRules {
			rawKeys = append(rawKeys, key)
		}
		sort.Strings(rawKeys)
		seen := make(map[Locale]string, len(opts.PluralRules))
		for _, rawKey := range rawKeys {
			locale, err := ParseLocale(rawKey)
			if err != nil {
				return nil, fmt.Errorf("%w: plural rule locale %q: %w", ErrInvalidOption, rawKey, err)
			}
			if previous, duplicate := seen[locale]; duplicate {
				return nil, fmt.Errorf("%w: plural rule locale %q duplicates %q", ErrInvalidOption, rawKey, previous)
			}
			seen[locale] = rawKey
			rule := opts.PluralRules[rawKey]
			if rule == nil {
				return nil, fmt.Errorf("%w: plural rule for %q is nil", ErrInvalidOption, rawKey)
			}
			pluralRules[locale] = rule
		}
	}
	sliceID := opts.SliceID
	if sliceID == 0 {
		sliceID = DefaultSliceID
	}
	sliceName := opts.SliceName
	if sliceName == "" {
		sliceName = DefaultSliceName
	}
	if app == nil {
		return nil, &wenyi.Error{Op: "i18n.New", Status: wenyi.StatusInvalidHandle, Message: "app is nil"}
	}
	runtime := app.Runtime()
	if runtime == nil || runtime.Store() == nil {
		return nil, &wenyi.Error{Op: "i18n.New", Status: wenyi.StatusInvalidHandle, Message: "application runtime is not live"}
	}
	if _, err := runtime.Info(); err != nil {
		return nil, err
	}
	store := runtime.Store()
	slice, err := store.CreateSlice(wenyi.SliceDesc{
		ID:    sliceID,
		Scope: wenyi.StoreScopeApp,
		Name:  sliceName,
		Fields: []wenyi.FieldSpec{
			{Key: LocaleKey, Kind: wenyi.KindString, Name: "locale"},
		},
	})
	if err != nil {
		return nil, err
	}
	if err := store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(slice, LocaleKey, wenyi.StringValue(initialLocale.String()))
	}); err != nil {
		_ = store.DestroySlice(slice)
		return nil, err
	}
	return &Service{
		store:         store,
		slice:         slice,
		sliceID:       sliceID,
		defaultLocale: defaultLocale,
		missing:       opts.Missing,
		pluralRules:   pluralRules,
		numberFormat:  opts.NumberFormat,
		dateFormat:    opts.DateFormat,
		catalogs:      make(map[Locale]map[string]string),
	}, nil
}

func errorStatus(err error) wenyi.Status {
	var structured *wenyi.Error
	if errors.As(err, &structured) {
		return structured.Status
	}
	var runtimeErr wenyi.RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Status
	}
	return wenyi.StatusInvalidState
}

func (s *Service) ready(op string) error {
	if s == nil {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "i18n service is not initialized"}
	}
	if s.closed.Load() {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "i18n service is closed"}
	}
	if s.store == nil || s.slice == 0 || s.defaultLocale == "" {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "i18n service is not initialized"}
	}
	return nil
}

// ensureRuntime verifies the service is open and the native slice is live on
// the owner thread. Catalog operations use it so catalog mutation follows the
// same owner-thread and App.Close rules as native store operations.
func (s *Service) ensureRuntime(op string) error {
	if err := s.ready(op); err != nil {
		return err
	}
	if _, err := s.store.Contains(s.slice, LocaleKey); err != nil {
		return err
	}
	return nil
}

// DefaultLocale returns the configured fallback locale.
func (s *Service) DefaultLocale() Locale {
	if s == nil {
		return ""
	}
	return s.defaultLocale
}

// Slice returns the native AppStore slice handle holding the active locale.
// The handle is owned by this service and becomes stale after Close/App.Close.
func (s *Service) Slice() wenyi.StoreSlice {
	if s == nil {
		return 0
	}
	return s.slice
}

// SliceID returns the configured native slice ID.
func (s *Service) SliceID() uint64 {
	if s == nil {
		return 0
	}
	return s.sliceID
}

func (s *Service) readLocale() (Locale, error) {
	value, err := s.store.Get(s.slice, LocaleKey)
	if err != nil {
		return "", err
	}
	if value.Kind != wenyi.KindString {
		return "", fmt.Errorf("%w: stored locale value has kind %d", ErrInvalidLocale, uint32(value.Kind))
	}
	locale, err := ParseLocale(value.String)
	if err != nil {
		return "", fmt.Errorf("stored locale: %w", err)
	}
	return locale, nil
}

// CurrentLocale reads and canonicalizes the active locale from the native
// store. If the native value was replaced externally with an invalid tag,
// CurrentLocale returns an error wrapping ErrInvalidLocale.
func (s *Service) CurrentLocale() (Locale, error) {
	if err := s.ready("Service.CurrentLocale"); err != nil {
		return "", err
	}
	return s.readLocale()
}

// SetLocale canonicalizes tag and commits it to the native store in one
// native transaction. Native bindings and subscriptions update on that single
// commit; setting the already active canonical locale dispatches no
// notification.
func (s *Service) SetLocale(tag string) error {
	if err := s.ready("Service.SetLocale"); err != nil {
		return err
	}
	locale, err := ParseLocale(tag)
	if err != nil {
		return err
	}
	return s.store.Transaction(func(tx *wenyi.StoreTx) error {
		return tx.Set(s.slice, LocaleKey, wenyi.StringValue(locale.String()))
	})
}

func (s *Service) fallbackChain(active Locale) []Locale {
	chain := make([]Locale, 0, 8)
	seen := make(map[Locale]struct{}, 8)
	add := func(locale Locale) {
		if locale == "" {
			return
		}
		for _, candidate := range locale.FallbackChain() {
			if _, duplicate := seen[candidate]; duplicate {
				continue
			}
			seen[candidate] = struct{}{}
			chain = append(chain, candidate)
		}
	}
	add(active)
	add(s.defaultLocale)
	return chain
}

func (s *Service) resolvePluralRule(chain []Locale) PluralRule {
	for _, locale := range chain {
		if rule, ok := s.pluralRules[locale]; ok && rule != nil {
			return rule
		}
	}
	for _, locale := range chain {
		switch locale.Language() {
		case "zh":
			return ChinesePluralRule{}
		case "en":
			return EnglishPluralRule{}
		}
	}
	return EnglishPluralRule{}
}

func (s *Service) missingFallback(key string) string {
	if s.missing == MissingReturnEmpty {
		return ""
	}
	return key
}

// Translate looks up key along the deterministic fallback chain and
// interpolates named args. A missing key returns the configured policy
// fallback text together with a *MissingKeyError diagnostic.
func (s *Service) Translate(key string, args Args) (string, error) {
	if err := s.ready("Service.Translate"); err != nil {
		return "", err
	}
	if err := validateMessageKey(key); err != nil {
		return "", err
	}
	locale, err := s.readLocale()
	if err != nil {
		return "", err
	}
	chain := s.fallbackChain(locale)
	s.catalogsMu.RLock()
	template := ""
	found := false
	for _, candidate := range chain {
		if messages, ok := s.catalogs[candidate]; ok {
			if text, ok := messages[key]; ok {
				template = text
				found = true
				break
			}
		}
	}
	s.catalogsMu.RUnlock()
	if !found {
		fallback := s.missingFallback(key)
		return fallback, &MissingKeyError{
			Key:          key,
			Locale:       locale,
			Tried:        append([]Locale(nil), chain...),
			Policy:       s.missing,
			FallbackText: fallback,
		}
	}
	return s.interpolate(locale, template, args), nil
}

// T is the UI convenience form of Translate: missing keys return the policy
// fallback text, and runtime errors (closed service, wrong thread, invalid
// stored locale) return key. Use Translate when errors matter.
func (s *Service) T(key string, args Args) string {
	text, err := s.Translate(key, args)
	if err == nil {
		return text
	}
	var missing *MissingKeyError
	if errors.As(err, &missing) {
		return missing.FallbackText
	}
	return key
}

// TranslatePlural selects the active locale's plural category, looks up
// "<key>.<category>" then "<key>.other" in each fallback locale in order, and
// interpolates args. Unless args already contains "count", the implicit
// "count" argument is formatted with the active locale's number formatter.
func (s *Service) TranslatePlural(key string, count float64, args Args) (string, error) {
	if err := s.ready("Service.TranslatePlural"); err != nil {
		return "", err
	}
	if err := validateMessageKey(key); err != nil {
		return "", err
	}
	locale, err := s.readLocale()
	if err != nil {
		return "", err
	}
	chain := s.fallbackChain(locale)
	category := s.resolvePluralRule(chain).Category(locale, count)
	if category == "" {
		category = PluralOther
	}
	categoryKey := key + "." + string(category)
	otherKey := key + "." + string(PluralOther)
	s.catalogsMu.RLock()
	template := ""
	found := false
	for _, candidate := range chain {
		messages, ok := s.catalogs[candidate]
		if !ok {
			continue
		}
		if text, ok := messages[categoryKey]; ok {
			template = text
			found = true
			break
		}
		if category != PluralOther {
			if text, ok := messages[otherKey]; ok {
				template = text
				found = true
				break
			}
		}
	}
	s.catalogsMu.RUnlock()
	if !found {
		fallback := s.missingFallback(key)
		return fallback, &MissingKeyError{
			Key:          key,
			Category:     category,
			Locale:       locale,
			Tried:        append([]Locale(nil), chain...),
			Policy:       s.missing,
			FallbackText: fallback,
		}
	}
	resolved := args
	if _, ok := args["count"]; !ok {
		copied := make(Args, len(args)+1)
		for name, value := range args {
			copied[name] = value
		}
		copied["count"] = s.formatNumberFor(locale, count)
		resolved = copied
	}
	return s.interpolate(locale, template, resolved), nil
}

// TPlural is the UI convenience form of TranslatePlural.
func (s *Service) TPlural(key string, count float64, args Args) string {
	text, err := s.TranslatePlural(key, count, args)
	if err == nil {
		return text
	}
	var missing *MissingKeyError
	if errors.As(err, &missing) {
		return missing.FallbackText
	}
	return key
}

// PluralCategory returns the plural category for count in the active locale
// using configured custom rules, built-in en/zh rules, or the English
// fallback rule.
func (s *Service) PluralCategory(count float64) (PluralCategory, error) {
	if err := s.ready("Service.PluralCategory"); err != nil {
		return "", err
	}
	locale, err := s.readLocale()
	if err != nil {
		return "", err
	}
	chain := s.fallbackChain(locale)
	category := s.resolvePluralRule(chain).Category(locale, count)
	if category == "" {
		category = PluralOther
	}
	return category, nil
}

// FormatNumber formats value using the configured NumberFormat hook or
// DefaultNumberFormat for the active locale.
func (s *Service) FormatNumber(value float64) (string, error) {
	if err := s.ready("Service.FormatNumber"); err != nil {
		return "", err
	}
	locale, err := s.readLocale()
	if err != nil {
		return "", err
	}
	return s.formatNumberFor(locale, value), nil
}

// FormatDate formats t using the configured DateFormat hook or
// DefaultDateFormat for the active locale.
func (s *Service) FormatDate(t time.Time) (string, error) {
	if err := s.ready("Service.FormatDate"); err != nil {
		return "", err
	}
	locale, err := s.readLocale()
	if err != nil {
		return "", err
	}
	return s.formatDateFor(locale, t), nil
}

// LocaleChange describes one committed locale transition. Old and New are
// canonical locales; an externally written invalid raw value yields the zero
// Locale for that side.
type LocaleChange struct {
	Old Locale
	New Locale
}

// Subscription is a native store subscription on the locale key.
type Subscription struct {
	store  *wenyi.StoreAPI
	handle wenyi.StoreSubscription

	mu     sync.Mutex
	closed bool
}

// Handle returns the native store subscription handle, or zero after Close.
func (sub *Subscription) Handle() wenyi.StoreSubscription {
	if sub == nil {
		return 0
	}
	sub.mu.Lock()
	defer sub.mu.Unlock()
	if sub.closed {
		return 0
	}
	return sub.handle
}

// Close removes the locale subscription. It is idempotent and succeeds after
// App.Close or slice destruction. Reentrant close from inside the callback is
// rejected with WY_ERR_REENTRANT and leaves the subscription active; a close
// from another goroutine returns WY_ERR_WRONG_THREAD without releasing it.
func (sub *Subscription) Close() error {
	if sub == nil {
		return nil
	}
	sub.mu.Lock()
	defer sub.mu.Unlock()
	if sub.closed {
		return nil
	}
	if sub.store == nil || sub.handle == 0 {
		sub.closed = true
		return nil
	}
	if err := sub.store.Unsubscribe(sub.handle); err != nil {
		if errorStatus(err) == wenyi.StatusInvalidHandle {
			sub.closed = true
			return nil
		}
		return err
	}
	sub.closed = true
	return nil
}

// Subscribe registers one coarse native store subscription on the locale key.
// The callback runs on the owner thread after a locale switch commits, once
// per commit; no callback is delivered for unrelated store keys or for setting
// the same canonical locale. Passing nil fn returns StatusInvalidArgument.
func (s *Service) Subscribe(fn func(LocaleChange)) (*Subscription, error) {
	if err := s.ready("Service.Subscribe"); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &wenyi.Error{Op: "Service.Subscribe", Status: wenyi.StatusInvalidArgument, Message: "locale subscription callback is nil"}
	}
	handle, err := s.store.Subscribe(s.slice, LocaleKey, func(change wenyi.StoreChange) {
		var out LocaleChange
		if change.Old != nil && change.Old.Kind == wenyi.KindString {
			if locale, err := ParseLocale(change.Old.String); err == nil {
				out.Old = locale
			}
		}
		if change.New != nil && change.New.Kind == wenyi.KindString {
			if locale, err := ParseLocale(change.New.String); err == nil {
				out.New = locale
			}
		}
		fn(out)
	})
	if err != nil {
		return nil, err
	}
	return &Subscription{store: s.store, handle: handle}, nil
}

// BindLocale attaches a native slice-key property binding from the stored
// locale string to one component property. Updates are applied immediately and
// inside native commits without a Go callback.
func (s *Service) BindLocale(target *wenyi.Element, property wenyi.Property, flags uint32) (wenyi.Binding, error) {
	if err := s.ready("Service.BindLocale"); err != nil {
		return 0, err
	}
	return s.store.BindSlice(target, property, s.slice, LocaleKey, flags)
}

// Close destroys the native slice owned by this service, removing its native
// bindings and subscriptions. It is idempotent and succeeds after App.Close.
// Non-owner-thread or reentrant close attempts return the native error and
// leave the service usable on the owner thread.
func (s *Service) Close() error {
	if s == nil {
		return nil
	}
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed.Load() {
		return nil
	}
	if s.store == nil || s.slice == 0 {
		s.closed.Store(true)
		return nil
	}
	if err := s.store.DestroySlice(s.slice); err != nil {
		if errorStatus(err) == wenyi.StatusInvalidHandle {
			s.closed.Store(true)
			return nil
		}
		return err
	}
	s.closed.Store(true)
	return nil
}
