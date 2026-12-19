// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestLocaleSwitchNativeBindingAndSubscription(t *testing.T) {
	app := newTestApp(t)
	window := newTestWindow(t, app)
	svc, err := New(app, Options{DefaultLocale: "en-US", InitialLocale: "en-US"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = svc.Close() }()
	if svc.SliceID() != DefaultSliceID || svc.Slice() == 0 {
		t.Fatalf("slice identity id=%d handle=%d", svc.SliceID(), svc.Slice())
	}
	label := wenyi.NewText(window.Root(), "placeholder",
		wenyi.NewStyle().Width(180).Height(24), wenyi.NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatalf("NewText: %v", label.Err())
	}
	binding, err := svc.BindLocale(label, wenyi.PropText, 0)
	if err != nil {
		t.Fatalf("BindLocale: %v", err)
	}
	if binding == 0 {
		t.Fatal("BindLocale returned zero handle")
	}
	if got := label.Text(); got != "en-US" {
		t.Fatalf("initial bound locale text = %q", got)
	}
	var changes []LocaleChange
	sub, err := svc.Subscribe(func(change LocaleChange) {
		changes = append(changes, change)
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if sub.Handle() == 0 {
		t.Fatal("active locale subscription has zero handle")
	}
	nativeStore := app.Runtime().Store()
	nativeValue, err := nativeStore.Get(svc.Slice(), LocaleKey)
	if err != nil || nativeValue.Kind != wenyi.KindString || nativeValue.String != "en-US" {
		t.Fatalf("native locale = %+v err=%v", nativeValue, err)
	}

	if err := svc.SetLocale("ZH_hans_cn"); err != nil {
		t.Fatalf("SetLocale: %v", err)
	}
	if got := label.Text(); got != "zh-Hans-CN" {
		t.Fatalf("bound locale after switch = %q", got)
	}
	if len(changes) != 1 || changes[0].Old != "en-US" || changes[0].New != "zh-Hans-CN" {
		t.Fatalf("changes after first switch = %+v", changes)
	}
	// Canonically equal tag is a native no-op (no commit notification).
	if err := svc.SetLocale("zh-Hans-CN"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 {
		t.Fatalf("canonical no-op notified: %+v", changes)
	}
	if err := svc.SetLocale("de-DE"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 2 || changes[1].Old != "zh-Hans-CN" || changes[1].New != "de-DE" {
		t.Fatalf("changes after second switch = %+v", changes)
	}
	if got := label.Text(); got != "de-DE" {
		t.Fatalf("bound locale after de switch = %q", got)
	}

	// Unrelated native store mutations and frame commits do not fire locale
	// subscriptions (no per-frame callback).
	unrelated, err := nativeStore.CreateSlice(wenyi.SliceDesc{
		ID: 8610, Scope: wenyi.StoreScopeApp, Name: "i18n-unrelated",
		Fields: []wenyi.FieldSpec{{Key: 1, Kind: wenyi.KindInt64, Name: "n"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice unrelated: %v", err)
	}
	defer func() { _ = nativeStore.DestroySlice(unrelated) }()
	for index := int64(0); index < 3; index++ {
		if err := nativeStore.Set(unrelated, 1, wenyi.IntValue(index)); err != nil {
			t.Fatal(err)
		}
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("window.Commit: %v", err)
	}
	if len(changes) != 2 {
		t.Fatalf("unrelated store/frame work notified locale subscribers: %+v", changes)
	}

	if err := nativeStore.Unbind(binding); err != nil {
		t.Fatalf("Unbind: %v", err)
	}
	if err := svc.SetLocale("fr"); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "de-DE" {
		t.Fatalf("unbound locale text changed to %q", got)
	}
	if len(changes) != 3 || changes[2].Old != "de-DE" || changes[2].New != "fr" {
		t.Fatalf("changes after unbind = %+v", changes)
	}

	// Direct native store writes are authoritative and still drive the same
	// subscription/binding path.
	if err := nativeStore.Set(svc.Slice(), LocaleKey, wenyi.StringValue("pt-BR")); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 4 || changes[3].Old != "fr" || changes[3].New != "pt-BR" {
		t.Fatalf("direct native write change = %+v", changes)
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != "pt-BR" {
		t.Fatalf("CurrentLocale after native write = %q err=%v", locale, err)
	}
	if got := label.Text(); got != "de-DE" {
		t.Fatalf("unbound label changed after native write: %q", got)
	}
	rebound, err := svc.BindLocale(label, wenyi.PropText, 0)
	if err != nil {
		t.Fatalf("rebind: %v", err)
	}
	if got := label.Text(); got != "pt-BR" {
		t.Fatalf("rebound label = %q, want pt-BR", got)
	}
	if err := nativeStore.Set(svc.Slice(), LocaleKey, wenyi.StringValue("en-GB")); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "en-GB" {
		t.Fatalf("bound label after direct native write = %q", got)
	}
	if len(changes) != 5 || changes[4].Old != "pt-BR" || changes[4].New != "en-GB" {
		t.Fatalf("changes after direct write = %+v", changes)
	}

	if err := sub.Close(); err != nil {
		t.Fatalf("sub.Close: %v", err)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("second sub.Close: %v", err)
	}
	if sub.Handle() != 0 {
		t.Fatal("closed subscription returned nonzero handle")
	}
	if err := svc.SetLocale("es"); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 5 {
		t.Fatalf("unsubscribed locale callback fired: %+v", changes)
	}
	if got := label.Text(); got != "es" {
		t.Fatalf("binding after unsubscribe = %q", got)
	}
	if err := nativeStore.Set(svc.Slice(), LocaleKey, wenyi.StringValue("bad_tag")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CurrentLocale(); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("invalid native locale error = %v", err)
	}
	if got := svc.T("missing", nil); got != "missing" {
		t.Fatalf("T with invalid native locale = %q", got)
	}
	if err := svc.SetLocale("en"); err != nil {
		t.Fatalf("repair SetLocale: %v", err)
	}
	if got := label.Text(); got != "en" {
		t.Fatalf("label after repair = %q", got)
	}
	if err := nativeStore.Unbind(rebound); err != nil {
		t.Fatalf("Unbind rebound: %v", err)
	}
	if _, err := svc.BindLocale(nil, wenyi.PropText, 0); err == nil {
		t.Fatal("BindLocale(nil) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestSubscriptionReentrancy(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	var sub *Subscription
	calls := 0
	var setErr, closeErr error
	sub, err = svc.Subscribe(func(LocaleChange) {
		calls++
		if setErr == nil {
			setErr = svc.SetLocale("fr")
		}
		if closeErr == nil {
			closeErr = sub.Close()
		}
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if err := svc.SetLocale("zh-CN"); err != nil {
		t.Fatalf("SetLocale: %v", err)
	}
	if calls != 1 {
		t.Fatalf("callback calls = %d, want 1", calls)
	}
	requireStatus(t, setErr, wenyi.StatusReentrant)
	requireStatus(t, closeErr, wenyi.StatusReentrant)
	if locale, err := svc.CurrentLocale(); err != nil || locale != "zh-CN" {
		t.Fatalf("locale after reentrant attempts = %q err=%v", locale, err)
	}
	if err := svc.SetLocale("de-DE"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("subscription did not stay active: calls=%d", calls)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("sub.Close outside callback: %v", err)
	}
	if err := svc.SetLocale("es"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("closed subscription still fired: calls=%d", calls)
	}
	if _, err := svc.Subscribe(nil); err == nil {
		t.Fatal("Subscribe(nil) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
}

func TestNewOptionsValidationAndSliceCollision(t *testing.T) {
	app := newTestApp(t)
	if _, err := New(nil, Options{DefaultLocale: "en"}); err == nil {
		t.Fatal("New(nil app) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := New(app, Options{}); err == nil || !errors.Is(err, ErrInvalidOption) || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("empty default locale error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "bad tag"}); err == nil || !errors.Is(err, ErrInvalidOption) || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("bad default locale error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "en", InitialLocale: "bad locale"}); err == nil || !errors.Is(err, ErrInvalidOption) || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("bad initial locale error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "en", Missing: MissingPolicy(99)}); err == nil || !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("bad missing policy error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "en", PluralRules: map[string]PluralRule{"bad tag": EnglishPluralRule{}}}); err == nil || !errors.Is(err, ErrInvalidOption) || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("bad plural rule locale error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "en", PluralRules: map[string]PluralRule{"en": nil}}); err == nil || !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("nil plural rule error = %v", err)
	}
	if _, err := New(app, Options{DefaultLocale: "en", PluralRules: map[string]PluralRule{
		"en": EnglishPluralRule{},
		"EN": ChinesePluralRule{},
	}}); err == nil || !errors.Is(err, ErrInvalidOption) {
		t.Fatalf("duplicate canonical plural rule error = %v", err)
	}
}

func TestSliceCollisionAndOffThreadNew(t *testing.T) {
	app := newTestApp(t)
	nativeStore := app.Runtime().Store()
	occupied, err := nativeStore.CreateSlice(wenyi.SliceDesc{
		ID: DefaultSliceID, Scope: wenyi.StoreScopeApp, Name: "occupied",
		Fields: []wenyi.FieldSpec{{Key: LocaleKey, Kind: wenyi.KindString, Name: "locale"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice occupied: %v", err)
	}
	if err := nativeStore.Set(occupied, LocaleKey, wenyi.StringValue("keep")); err != nil {
		t.Fatal(err)
	}
	if _, err := New(app, Options{DefaultLocale: "en"}); err == nil {
		t.Fatal("New with colliding slice ID must fail")
	} else {
		requireStatus(t, err, wenyi.StatusAlreadyExists)
	}
	if value, err := nativeStore.Get(occupied, LocaleKey); err != nil || value.String != "keep" {
		t.Fatalf("existing slice damaged by collision: %+v err=%v", value, err)
	}
	svc, err := New(app, Options{DefaultLocale: "en", SliceID: 8501, SliceName: "i18n-custom"})
	if err != nil {
		t.Fatalf("New custom slice: %v", err)
	}
	if svc.SliceID() != 8501 || svc.Slice() == 0 || svc.DefaultLocale() != "en" {
		t.Fatalf("custom service identity: id=%d slice=%d default=%q", svc.SliceID(), svc.Slice(), svc.DefaultLocale())
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != "en" {
		t.Fatalf("initial locale = %q err=%v", locale, err)
	}
	if err := svc.Close(); err != nil {
		t.Fatalf("Close custom: %v", err)
	}

	// Off-thread New fails before creating its slice.
	app2 := newTestApp(t)
	if err := runOffThread(func() error {
		_, err := New(app2, Options{DefaultLocale: "en"})
		return err
	}); err == nil {
		t.Fatal("off-thread New must fail")
	} else {
		requireStatus(t, err, wenyi.StatusWrongThread)
	}
	svc2, err := New(app2, Options{DefaultLocale: "zh_hans_cn"})
	if err != nil {
		t.Fatalf("New after off-thread failure: %v", err)
	}
	if svc2.DefaultLocale() != "zh-Hans-CN" {
		t.Fatalf("canonical default locale = %q", svc2.DefaultLocale())
	}
	if locale, err := svc2.CurrentLocale(); err != nil || locale != "zh-Hans-CN" {
		t.Fatalf("default-initial locale = %q err=%v", locale, err)
	}
	app2.Close()
	if _, err := New(app2, Options{DefaultLocale: "en"}); err == nil {
		t.Fatal("New after App.Close must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	_ = svc2.Close()
}

func runOffThread(fn func() error) error {
	done := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				done <- errors.New("off-thread panic")
			}
		}()
		done <- fn()
	}()
	return <-done
}

func TestOwnerThreadCloseAppAndClosedService(t *testing.T) {
	app := newTestApp(t)
	window := newTestWindow(t, app)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	label := wenyi.NewText(window.Root(), "placeholder",
		wenyi.NewStyle().Width(160).Height(24), wenyi.NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatalf("NewText: %v", label.Err())
	}
	if _, err := svc.BindLocale(label, wenyi.PropText, 0); err != nil {
		t.Fatalf("BindLocale: %v", err)
	}
	sub, err := svc.Subscribe(func(LocaleChange) {})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	offThreadCases := []struct {
		name string
		fn   func() error
	}{
		{"CurrentLocale", func() error { _, err := svc.CurrentLocale(); return err }},
		{"SetLocale", func() error { return svc.SetLocale("fr") }},
		{"Translate", func() error { _, err := svc.Translate("k", nil); return err }},
		{"TranslatePlural", func() error { _, err := svc.TranslatePlural("k", 1, nil); return err }},
		{"PluralCategory", func() error { _, err := svc.PluralCategory(1); return err }},
		{"FormatNumber", func() error { _, err := svc.FormatNumber(1); return err }},
		{"FormatDate", func() error { _, err := svc.FormatDate(time.Now()); return err }},
		{"LoadCatalog", func() error { return svc.LoadCatalog("en", map[string]string{"a": "b"}) }},
		{"LoadNestedCatalog", func() error { return svc.LoadNestedCatalog("en", map[string]any{"a": "b"}) }},
		{"LoadJSONCatalog", func() error { return svc.LoadJSONCatalog("en", []byte(`{"a":"b"}`)) }},
		{"LoadJSONCatalogFile", func() error { return svc.LoadJSONCatalogFile("en", "unused.json") }},
		{"Subscribe", func() error { _, err := svc.Subscribe(func(LocaleChange) {}); return err }},
		{"Close", func() error { return svc.Close() }},
	}
	for _, tc := range offThreadCases {
		err := runOffThread(tc.fn)
		if err == nil {
			t.Fatalf("off-thread %s unexpectedly succeeded", tc.name)
		}
		requireStatus(t, err, wenyi.StatusWrongThread)
	}
	if err := runOffThread(func() error {
		if got := svc.T("k", nil); got != "k" {
			return fmt.Errorf("T off-thread = %q", got)
		}
		return nil
	}); err != nil {
		t.Fatalf("off-thread T check failed: %v", err)
	}
	if err := runOffThread(func() error {
		_, err := svc.BindLocale(label, wenyi.PropText, 0)
		return err
	}); err == nil {
		t.Fatal("off-thread BindLocale unexpectedly succeeded")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != "en" {
		t.Fatalf("service damaged by off-thread calls: %q err=%v", locale, err)
	}
	if err := svc.SetLocale("fr"); err != nil {
		t.Fatalf("SetLocale after off-thread failures: %v", err)
	}

	if err := svc.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := svc.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	closedCases := []struct {
		name string
		fn   func() error
	}{
		{"CurrentLocale", func() error { _, err := svc.CurrentLocale(); return err }},
		{"SetLocale", func() error { return svc.SetLocale("de") }},
		{"Translate", func() error { _, err := svc.Translate("k", nil); return err }},
		{"TranslatePlural", func() error { _, err := svc.TranslatePlural("k", 1, nil); return err }},
		{"PluralCategory", func() error { _, err := svc.PluralCategory(1); return err }},
		{"FormatNumber", func() error { _, err := svc.FormatNumber(1); return err }},
		{"FormatDate", func() error { _, err := svc.FormatDate(time.Now()); return err }},
		{"LoadCatalog", func() error { return svc.LoadCatalog("en", map[string]string{"a": "b"}) }},
		{"LoadNestedCatalog", func() error { return svc.LoadNestedCatalog("en", nil) }},
		{"LoadJSONCatalog", func() error { return svc.LoadJSONCatalog("en", []byte(`{}`)) }},
		{"LoadJSONCatalogFile", func() error { return svc.LoadJSONCatalogFile("en", "unused.json") }},
		{"Subscribe", func() error { _, err := svc.Subscribe(func(LocaleChange) {}); return err }},
		{"BindLocale", func() error { _, err := svc.BindLocale(label, wenyi.PropText, 0); return err }},
	}
	for _, tc := range closedCases {
		requireStatus(t, tc.fn(), wenyi.StatusInvalidHandle)
	}
	if got := svc.T("k", nil); got != "k" {
		t.Fatalf("T on closed service = %q, want key", got)
	}
	if got := svc.TPlural("k", 1, nil); got != "k" {
		t.Fatalf("TPlural on closed service = %q, want key", got)
	}
	if svc.CatalogLocales() != nil {
		t.Fatalf("CatalogLocales on closed service = %v, want nil", svc.CatalogLocales())
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("sub.Close after service Close: %v", err)
	}
	if sub.Handle() != 0 {
		t.Fatal("closed subscription returned nonzero handle")
	}
	if _, err := app.Runtime().Store().Get(svc.Slice(), LocaleKey); err == nil {
		t.Fatal("native get after service Close must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	// App.Close without Service.Close.
	svc2, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en", SliceID: 8601})
	if err != nil {
		t.Fatalf("New svc2: %v", err)
	}
	sub2, err := svc2.Subscribe(func(LocaleChange) {})
	if err != nil {
		t.Fatalf("Subscribe svc2: %v", err)
	}
	app.Close()
	appClosedCases := []struct {
		name string
		fn   func() error
	}{
		{"CurrentLocale", func() error { _, err := svc2.CurrentLocale(); return err }},
		{"SetLocale", func() error { return svc2.SetLocale("de") }},
		{"Translate", func() error { _, err := svc2.Translate("k", nil); return err }},
		{"TranslatePlural", func() error { _, err := svc2.TranslatePlural("k", 1, nil); return err }},
		{"PluralCategory", func() error { _, err := svc2.PluralCategory(1); return err }},
		{"FormatNumber", func() error { _, err := svc2.FormatNumber(1); return err }},
		{"FormatDate", func() error { _, err := svc2.FormatDate(time.Now()); return err }},
		{"LoadCatalog", func() error { return svc2.LoadCatalog("en", map[string]string{"a": "b"}) }},
		{"LoadNestedCatalog", func() error { return svc2.LoadNestedCatalog("en", nil) }},
		{"LoadJSONCatalog", func() error { return svc2.LoadJSONCatalog("en", []byte(`{}`)) }},
		{"Subscribe", func() error { _, err := svc2.Subscribe(func(LocaleChange) {}); return err }},
		{"BindLocale", func() error { _, err := svc2.BindLocale(label, wenyi.PropText, 0); return err }},
	}
	for _, tc := range appClosedCases {
		requireStatus(t, tc.fn(), wenyi.StatusInvalidHandle)
	}
	if got := svc2.T("k", nil); got != "k" {
		t.Fatalf("T after App.Close = %q, want key", got)
	}
	if err := sub2.Close(); err != nil {
		t.Fatalf("sub2.Close after App.Close: %v", err)
	}
	if err := svc2.Close(); err != nil {
		t.Fatalf("Service.Close after App.Close: %v", err)
	}
}

func TestConcurrentOffThreadUsage(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	if err := svc.LoadCatalog("en", map[string]string{"hello": "Hello {name}"}); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	const iterations = 6
	var wait sync.WaitGroup
	errs := make(chan error, workers*iterations*4)
	for worker := 0; worker < workers; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := 0; index < iterations; index++ {
				if _, err := svc.Translate("hello", Args{"name": "x"}); err == nil {
					errs <- errors.New("Translate succeeded off-thread")
				} else if errorStatus(err) != wenyi.StatusWrongThread {
					errs <- err
				}
				if err := svc.SetLocale("fr"); err == nil || errorStatus(err) != wenyi.StatusWrongThread {
					errs <- err
				}
				if err := svc.LoadCatalog("en", map[string]string{"hello": "changed"}); err == nil || errorStatus(err) != wenyi.StatusWrongThread {
					errs <- err
				}
				if _, err := svc.CurrentLocale(); err == nil || errorStatus(err) != wenyi.StatusWrongThread {
					errs <- err
				}
				if _, err := svc.PluralCategory(2); err == nil || errorStatus(err) != wenyi.StatusWrongThread {
					errs <- err
				}
				_ = svc.CatalogLocales()
			}
		}()
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err == nil {
			continue
		}
		if errorStatus(err) == wenyi.StatusWrongThread {
			continue
		}
		t.Fatalf("off-thread call returned unexpected error: %v", err)
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != "en" {
		t.Fatalf("owner locale after concurrent misuse = %q err=%v", locale, err)
	}
	if got, err := svc.Translate("hello", Args{"name": "Ada"}); err != nil || got != "Hello Ada" {
		t.Fatalf("owner Translate after concurrent misuse = %q err=%v", got, err)
	}
	if err := svc.SetLocale("fr"); err != nil {
		t.Fatalf("owner SetLocale after concurrent misuse: %v", err)
	}
}
