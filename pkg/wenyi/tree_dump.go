// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"strings"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Extended tree dump format flags (WY_TREE_DUMP_*).
const (
	TreeDumpPretty  uint32 = cabi.TreeDumpPretty
	TreeDumpSummary uint32 = cabi.TreeDumpSummary
)

// Public node kinds (wy_node_kind). TreeDumpOptions.KindMask uses the matching
// bit (1 << NodeKind*) for each kind.
const (
	NodeKindBox    uint32 = cabi.NodeKindBox
	NodeKindText   uint32 = cabi.NodeKindText
	NodeKindCanvas uint32 = cabi.NodeKindCanvas
	NodeKindImage  uint32 = cabi.NodeKindImage
	NodeKindView3D uint32 = cabi.NodeKindView3D
)

const (
	treeDumpFlagsMask    = TreeDumpPretty | TreeDumpSummary
	treeDumpKindMaskBits = (uint32(1) << (NodeKindView3D + 1)) - 1
)

// TreeDumpOptions mirrors the options of wy_tree_dump_desc for extended tree
// dumps. The zero value produces the same compact full-tree JSON as DumpTree.
type TreeDumpOptions struct {
	// Flags accepts TreeDumpPretty (indented JSON preserving the compact
	// structure) and TreeDumpSummary (concise node records with mode:"summary"
	// carrying path, kind, debug_name, layout, key style fields, text and
	// children).
	Flags uint32
	// Node selects one subtree root handle; 0 selects the scene root.
	Node uint64
	// DebugName filters to nodes whose debug name exactly matches; each match
	// is emitted with its descendants. An empty string means no filter.
	DebugName string
	// DebugNamePrefix filters to nodes whose debug name starts with the prefix;
	// each match is emitted with its descendants. An empty string means no
	// filter.
	DebugNamePrefix string
	// KindMask selects nodes whose wy_node_kind bit (1 << NodeKind*) is set and
	// includes their descendants. 0 means all kinds.
	KindMask uint32
	// Indent is the pretty-print indentation in spaces per level. 0 selects 2;
	// the valid range is 1..16.
	Indent uint32
}

func validateTreeDumpOptions(op string, opts TreeDumpOptions) error {
	if opts.Flags&^treeDumpFlagsMask != 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "tree dump flags contain unknown bits"}
	}
	if opts.KindMask&^treeDumpKindMaskBits != 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "tree dump kind mask contains unknown node kinds"}
	}
	if opts.Indent > 16 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "tree dump indent must be between 0 and 16"}
	}
	if strings.IndexByte(opts.DebugName, 0) >= 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "tree dump debug name must not contain a NUL byte"}
	}
	if strings.IndexByte(opts.DebugNamePrefix, 0) >= 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "tree dump debug name prefix must not contain a NUL byte"}
	}
	return nil
}

func treeDumpExResult(
	api *cabi.API,
	op string,
	opts TreeDumpOptions,
	call func(desc *cabi.TreeDumpDesc, out *unsafe.Pointer) int32,
	errFor func(int32) error,
) (string, error) {
	if err := validateTreeDumpOptions(op, opts); err != nil {
		return "", err
	}
	desc := cabi.TreeDumpDesc{
		StructSize: cabi.SizeofTreeDumpDesc,
		Flags:      opts.Flags,
		Node:       opts.Node,
		KindMask:   opts.KindMask,
		Indent:     opts.Indent,
	}
	var debugNamePtr, debugNamePrefixPtr *byte
	var debugNameBuf, debugNamePrefixBuf []byte
	if opts.DebugName != "" {
		debugNamePtr, debugNameBuf = cstr(opts.DebugName)
		desc.DebugName = debugNamePtr
	}
	if opts.DebugNamePrefix != "" {
		debugNamePrefixPtr, debugNamePrefixBuf = cstr(opts.DebugNamePrefix)
		desc.DebugNamePrefix = debugNamePrefixPtr
	}
	var buffer unsafe.Pointer
	status := call(&desc, &buffer)
	runtime.KeepAlive(&desc)
	runtime.KeepAlive(debugNamePtr)
	runtime.KeepAlive(debugNameBuf)
	runtime.KeepAlive(debugNamePrefixPtr)
	runtime.KeepAlive(debugNamePrefixBuf)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, errFor)
}

// DumpTreeEx returns the context scene tree JSON using wy_context_dump_tree_ex
// with TreeDumpOptions formatting and filters. The zero options match DumpTree.
// The query is read-only and owner-thread confined; closed or nil Apps return
// StatusInvalidHandle, off-owner-thread calls return StatusWrongThread, invalid
// option bit fields return StatusInvalidArgument without a native call, and an
// unknown subtree node handle returns StatusInvalidHandle.
func (a *App) DumpTreeEx(opts TreeDumpOptions) (string, error) {
	const op = "App.DumpTreeEx"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return treeDumpExResult(api, op, opts, func(desc *cabi.TreeDumpDesc, out *unsafe.Pointer) int32 {
		return api.ContextDumpTreeEx(ctx, desc, out)
	}, contextDiagnosticError(ctx, op))
}

// DumpTreeEx returns this window scene tree JSON using extended tree dump
// options. Headless windows use wy_context_dump_tree_ex on their shared scene
// context; native windows use wy_window_dump_tree_ex. The zero options match
// DumpTree. The query is read-only and owner-thread confined; closed or nil
// windows return StatusInvalidHandle, off-owner-thread calls return
// StatusWrongThread, invalid option bit fields return StatusInvalidArgument
// without a native call, and an unknown subtree node handle returns
// StatusInvalidHandle.
func (w *Window) DumpTreeEx(opts TreeDumpOptions) (string, error) {
	const op = "Window.DumpTreeEx"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	if w.headless {
		return treeDumpExResult(api, op, opts, func(desc *cabi.TreeDumpDesc, out *unsafe.Pointer) int32 {
			return api.ContextDumpTreeEx(ctx, desc, out)
		}, contextDiagnosticError(ctx, op))
	}
	native := w.native
	return treeDumpExResult(api, op, opts, func(desc *cabi.TreeDumpDesc, out *unsafe.Pointer) int32 {
		return api.WindowDumpTreeEx(native, desc, out)
	}, contextDiagnosticError(ctx, op))
}
