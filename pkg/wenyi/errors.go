// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"strings"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Status is a wenyi C ABI status code. WY_OK is 0 and every error is negative.
type Status int32

// Public status values mirrored from include/wenyi/wenyi.h.
const (
	StatusOK                Status = Status(cabi.OK)
	StatusInvalidArgument   Status = Status(cabi.ErrInvalidArgument)
	StatusInvalidHandle     Status = Status(cabi.ErrInvalidHandle)
	StatusOutOfMemory       Status = Status(cabi.ErrOutOfMemory)
	StatusGPU               Status = Status(cabi.ErrGPU)
	StatusIO                Status = Status(cabi.ErrIO)
	StatusUnsupported       Status = Status(cabi.ErrUnsupported)
	StatusInvalidState      Status = Status(cabi.ErrInvalidState)
	StatusWrongThread       Status = Status(cabi.ErrWrongThread)
	StatusReentrant         Status = Status(cabi.ErrReentrant)
	StatusBusy              Status = Status(cabi.ErrBusy)
	StatusTimeout           Status = Status(cabi.ErrTimeout)
	StatusCanceled          Status = Status(cabi.ErrCanceled)
	StatusABITooOld         Status = Status(cabi.ErrABITooOld)
	StatusABIStructTooSmall Status = Status(cabi.ErrABIStructTooSmall)
	StatusABIFeatureMissing Status = Status(cabi.ErrABIFeatureMissing)
	StatusDeviceLost        Status = Status(cabi.ErrDeviceLost)
	StatusSuspended         Status = Status(cabi.ErrSuspended)
	StatusNotFound          Status = Status(cabi.ErrNotFound)
	StatusAlreadyExists     Status = Status(cabi.ErrAlreadyExists)
	StatusLimit             Status = Status(cabi.ErrLimit)
	StatusReadOnly          Status = Status(cabi.ErrReadOnly)
	StatusSecure            Status = Status(cabi.ErrSecure)
	StatusDenied            Status = Status(cabi.ErrDenied)
	StatusPlatform          Status = Status(cabi.ErrPlatform)
	StatusQuery             Status = Status(cabi.ErrQuery)
)

// Error domains (WY_DOMAIN_*) carried by wy_error.domain and
// Error.Domain. Unknown/non-domain values map to "unknown" in
// ErrorDomainName, matching the native contract.
const (
	DomainABI         int32 = cabi.DomainABI
	DomainArgument    int32 = cabi.DomainArgument
	DomainState       int32 = cabi.DomainState
	DomainMemory      int32 = cabi.DomainMemory
	DomainIO          int32 = cabi.DomainIO
	DomainGPU         int32 = cabi.DomainGPU
	DomainPlatform    int32 = cabi.DomainPlatform
	DomainComponent   int32 = cabi.DomainComponent
	DomainQuery       int32 = cabi.DomainQuery
	DomainResource    int32 = cabi.DomainResource
	DomainA11y        int32 = cabi.DomainA11y
	DomainStyle       int32 = cabi.DomainStyle
	DomainData        int32 = cabi.DomainData
	DomainDialog      int32 = cabi.DomainDialog
	DomainAnimation   int32 = cabi.DomainAnimation
	DomainDiagnostics int32 = cabi.DomainDiagnostics
	Domain3D          int32 = cabi.Domain3D
)

var statusNames = map[Status]string{
	StatusOK:                "WY_OK",
	StatusInvalidArgument:   "WY_ERR_INVALID_ARGUMENT",
	StatusInvalidHandle:     "WY_ERR_INVALID_HANDLE",
	StatusOutOfMemory:       "WY_ERR_OUT_OF_MEMORY",
	StatusGPU:               "WY_ERR_GPU",
	StatusIO:                "WY_ERR_IO",
	StatusUnsupported:       "WY_ERR_UNSUPPORTED",
	StatusInvalidState:      "WY_ERR_INVALID_STATE",
	StatusWrongThread:       "WY_ERR_WRONG_THREAD",
	StatusReentrant:         "WY_ERR_REENTRANT",
	StatusBusy:              "WY_ERR_BUSY",
	StatusTimeout:           "WY_ERR_TIMEOUT",
	StatusCanceled:          "WY_ERR_CANCELED",
	StatusABITooOld:         "WY_ERR_ABI_TOO_OLD",
	StatusABIStructTooSmall: "WY_ERR_ABI_STRUCT_TOO_SMALL",
	StatusABIFeatureMissing: "WY_ERR_ABI_FEATURE_MISSING",
	StatusDeviceLost:        "WY_ERR_DEVICE_LOST",
	StatusSuspended:         "WY_ERR_SUSPENDED",
	StatusNotFound:          "WY_ERR_NOT_FOUND",
	StatusAlreadyExists:     "WY_ERR_ALREADY_EXISTS",
	StatusLimit:             "WY_ERR_LIMIT",
	StatusReadOnly:          "WY_ERR_READ_ONLY",
	StatusSecure:            "WY_ERR_SECURE",
	StatusDenied:            "WY_ERR_DENIED",
	StatusPlatform:          "WY_ERR_PLATFORM",
	StatusQuery:             "WY_ERR_QUERY",
}

// Name returns the stable C status name.
func (s Status) Name() string {
	if name, ok := statusNames[s]; ok {
		return name
	}
	return fmt.Sprintf("wy_status(%d)", int32(s))
}

// OK reports whether the status is WY_OK.
func (s Status) OK() bool { return s == StatusOK }

// ErrorDomainName returns the stable native name for an error domain through
// wy_error_domain_name. Domain* constants mirror WY_DOMAIN_* and map to their
// names ("abi", "argument", ..., "3d"); unknown domains return "unknown" with a
// nil error, matching the native contract. The borrowed native string is copied
// into Go memory before returning.
func ErrorDomainName(domain int32) (string, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	return callABIString("wy_error_domain_name", func(out *cabi.Str) int32 {
		return api.ErrorDomainName(domain, out)
	})
}

// Error is a structured binding error: the failed operation, C status and any
// context error message reported by the wenyi library.
type Error struct {
	Op               string
	Status           Status
	Message          string
	ContextOperation string
	Domain           int32
	Code             int32
	Severity         int32
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	var b strings.Builder
	b.WriteString("wenyi: ")
	if e.Op != "" {
		b.WriteString(e.Op)
		b.WriteString(": ")
	}
	msg := e.Message
	if msg == "" && e.ContextOperation != "" {
		msg = e.ContextOperation
	}
	if msg != "" {
		b.WriteString(msg)
		b.WriteString(": ")
	}
	b.WriteString(e.Status.Name())
	if e.ContextOperation != "" && e.ContextOperation != e.Op {
		b.WriteString(" (context op ")
		b.WriteString(e.ContextOperation)
		b.WriteByte(')')
	}
	return b.String()
}

// Status returns the C status carried by the error.
func (e *Error) StatusCode() Status {
	if e == nil {
		return StatusOK
	}
	return e.Status
}

func statusError(op string, status int32) *Error {
	return &Error{Op: op, Status: Status(status)}
}

// contextError snapshots the structured context error and fills the operation
// and status when the C call did not report them.
func contextError(ctx contextPtr, op string, status int32) *Error {
	e := &Error{Op: op, Status: Status(status)}
	api := getAPI()
	if api == nil || ctx == nil {
		return e
	}
	raw := cabi.Error{StructSize: cabi.SizeofError}
	if api.ContextGetError(ctx, &raw) != cabi.OK {
		return e
	}
	if raw.Status != 0 && raw.Status != status {
		// Ignore a stale context error record from an earlier failed call; the
		// status returned by this call is authoritative.
		return e
	}
	if raw.Status != 0 {
		e.Status = Status(raw.Status)
	}
	e.Domain = raw.Domain
	e.Code = raw.Code
	e.Severity = raw.Severity
	if raw.Message.Len != 0 && raw.Message.Data != nil {
		e.Message = cStringN(raw.Message.Data, raw.Message.Len)
	}
	if raw.Operation.Len != 0 && raw.Operation.Data != nil {
		e.ContextOperation = cStringN(raw.Operation.Data, raw.Operation.Len)
	}
	return e
}

// opError converts a non-OK status into a *Error carrying context details.
func opError(ctx contextPtr, op string, status int32) error {
	if status == cabi.OK {
		return nil
	}
	return contextError(ctx, op, status)
}

// invalidHandleError reports a stale or closed wrapper without touching C.
func invalidHandleError(op string) error {
	return &Error{Op: op, Status: StatusInvalidHandle, Message: "element or window is no longer valid"}
}
