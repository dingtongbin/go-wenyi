// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// Raw component query IDs synced from include/wenyi/wenyi_components.h for
// callers that need to identify records returned by diagnostics or automation
// tools. High-level Element query helpers decode the same IDs.
const (
	QueryTextCaretAt    uint32 = cabi.QueryTextCaretAt
	QueryTextOffsetAt   uint32 = cabi.QueryTextOffsetAt
	QueryCaretRect      uint32 = cabi.QueryCaretRect
	QuerySelectionRects uint32 = cabi.QuerySelectionRects
	QueryLineCount      uint32 = cabi.QueryLineCount
	QueryLineMetrics    uint32 = cabi.QueryLineMetrics
	QueryTextMetrics    uint32 = cabi.QueryTextMetrics

	QueryOverlayLayer     uint32 = cabi.QueryOverlayLayer
	QueryOverlayPlacement uint32 = cabi.QueryOverlayPlacement
	QueryCompositeState   uint32 = cabi.QueryCompositeState
	QueryCompositeItem    uint32 = cabi.QueryCompositeItem
	QueryPresence         uint32 = cabi.QueryPresence
	QueryA11yRelations    uint32 = cabi.QueryA11yRelations
)
