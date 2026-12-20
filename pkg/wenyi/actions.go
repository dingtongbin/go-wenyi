// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// Action is a public component action ID (WY_ACTION_*). Semantic automation
// invokes actions through the same component action/query/event path used by
// human input; see Window.AutomationInvokeJSON and App.AutomationInvokeJSON.
type Action uint32

// Component action IDs mirrored from include/wenyi/wenyi_components.h.
const (
	ActionFocus           Action = Action(cabi.ActionFocus)
	ActionBlur            Action = Action(cabi.ActionBlur)
	ActionActivate        Action = Action(cabi.ActionActivate)
	ActionToggle          Action = Action(cabi.ActionToggle)
	ActionSetValue        Action = Action(cabi.ActionSetValue)
	ActionIncrement       Action = Action(cabi.ActionIncrement)
	ActionDecrement       Action = Action(cabi.ActionDecrement)
	ActionOpen            Action = Action(cabi.ActionOpen)
	ActionClose           Action = Action(cabi.ActionClose)
	ActionDismiss         Action = Action(cabi.ActionDismiss)
	ActionSubmit          Action = Action(cabi.ActionSubmit)
	ActionCancel          Action = Action(cabi.ActionCancel)
	ActionConfirm         Action = Action(cabi.ActionConfirm)
	ActionSelect          Action = Action(cabi.ActionSelect)
	ActionScrollTo        Action = Action(cabi.ActionScrollTo)
	ActionScrollBy        Action = Action(cabi.ActionScrollBy)
	ActionEnsureVisible   Action = Action(cabi.ActionEnsureVisible)
	ActionSelectIndex     Action = Action(cabi.ActionSelectIndex)
	ActionCopy            Action = Action(cabi.ActionCopy)
	ActionCut             Action = Action(cabi.ActionCut)
	ActionPaste           Action = Action(cabi.ActionPaste)
	ActionUndo            Action = Action(cabi.ActionUndo)
	ActionRedo            Action = Action(cabi.ActionRedo)
	ActionClear           Action = Action(cabi.ActionClear)
	ActionRefresh         Action = Action(cabi.ActionRefresh)
	ActionShow            Action = Action(cabi.ActionShow)
	ActionHide            Action = Action(cabi.ActionHide)
	ActionTick            Action = Action(cabi.ActionTick)
	ActionBeginEdit       Action = Action(cabi.ActionBeginEdit)
	ActionEndEdit         Action = Action(cabi.ActionEndEdit)
	ActionCommitText      Action = Action(cabi.ActionCommitText)
	ActionSetSelection    Action = Action(cabi.ActionSetSelection)
	ActionSetCaret        Action = Action(cabi.ActionSetCaret)
	ActionFocusFirst      Action = Action(cabi.ActionFocusFirst)
	ActionFocusLast       Action = Action(cabi.ActionFocusLast)
	ActionFocusNext       Action = Action(cabi.ActionFocusNext)
	ActionFocusPrev       Action = Action(cabi.ActionFocusPrev)
	ActionAddFocusable    Action = Action(cabi.ActionAddFocusable)
	ActionRemoveFocusable Action = Action(cabi.ActionRemoveFocusable)
	ActionClearFocusables Action = Action(cabi.ActionClearFocusables)
	ActionActivateScope   Action = Action(cabi.ActionActivateScope)
	ActionDeactivateScope Action = Action(cabi.ActionDeactivateScope)
	ActionAppendItem      Action = Action(cabi.ActionAppendItem)
	ActionRemoveItem      Action = Action(cabi.ActionRemoveItem)
	ActionClearItems      Action = Action(cabi.ActionClearItems)
	ActionSetItemCount    Action = Action(cabi.ActionSetItemCount)
	ActionSetItemText     Action = Action(cabi.ActionSetItemText)
	ActionSetTextProvider Action = Action(cabi.ActionSetTextProvider)
	ActionAdvance         Action = Action(cabi.ActionAdvance)
)
