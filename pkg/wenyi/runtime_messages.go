// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Message is a stable application message ID. MessageAny is the subscription
// wildcard and is never a valid send/request ID.
type Message uint64

// MessageAny subscribes to every message ID.
const MessageAny Message = Message(cabi.AppMessageAny)

// MessageSubscription is a normal or request-handler subscription handle.
type MessageSubscription uint64

// Request is a pending request/reply correlation handle.
type Request uint64

// MessageHandler receives ordinary sends and broadcasts on the owner thread.
// payload is a copied Go value (nil when the sender supplied none).
type MessageHandler func(sender, target AppWindow, message Message, payload *Value)

// RequestHandler receives request deliveries on the owner thread. The handler
// may call Reply immediately or later; Reply only enqueues the response.
type RequestHandler func(sender, target AppWindow, message Message, request Request, payload *Value)

// ReplyHandler receives a queued response on the owner thread. status is
// StatusOK for an application reply or a runtime error such as NotFound or
// Canceled. payload is copied from the native queue record.
type ReplyHandler func(request Request, status Status, payload *Value)

// MessageRequest describes one asynchronous request/reply operation.
type MessageRequest struct {
	Sender  AppWindow
	Target  AppWindow
	Message Message
	Payload *Value
	Reply   ReplyHandler
}

type messageSubRef struct {
	cbID   uintptr
	window AppWindow
}

type requestRef struct {
	cbID   uintptr
	sender AppWindow
	target AppWindow
}

// MessagesAPI is the Go facade over the typed in-process message bus. Payloads
// are copied by the native runtime into its ordered owner-thread queue.
type MessagesAPI struct {
	rt *Runtime

	mu    sync.Mutex
	subCB map[MessageSubscription]messageSubRef
	reqCB map[Request]requestRef
}

func newMessagesAPI(rt *Runtime) *MessagesAPI {
	return &MessagesAPI{
		rt:    rt,
		subCB: make(map[MessageSubscription]messageSubRef),
		reqCB: make(map[Request]requestRef),
	}
}

// Send queues one targeted message. sender/target are registered runtime
// window IDs or 0 for the application.
func (m *MessagesAPI) Send(sender, target AppWindow, message Message, payload *Value) error {
	if m == nil {
		return runtimeInvalidError("Messages.Send")
	}
	if err := m.rt.valid("Messages.Send"); err != nil {
		return err
	}
	var encoded encodedValue
	var ptr *cabi.Value
	if payload != nil {
		encoded = encodeValue(*payload)
		ptr = &encoded.raw
	}
	status := m.rt.app.api.AppMessageSend(m.rt.app.runtime, uint64(sender), uint64(target), uint64(message), ptr)
	runtime.KeepAlive(encoded)
	return m.rt.appOpError("Messages.Send", status)
}

// Broadcast queues one broadcast delivered to every matching live subscription
// once at pump time.
func (m *MessagesAPI) Broadcast(sender AppWindow, message Message, payload *Value) error {
	if m == nil {
		return runtimeInvalidError("Messages.Broadcast")
	}
	if err := m.rt.valid("Messages.Broadcast"); err != nil {
		return err
	}
	var encoded encodedValue
	var ptr *cabi.Value
	if payload != nil {
		encoded = encodeValue(*payload)
		ptr = &encoded.raw
	}
	status := m.rt.app.api.AppMessageBroadcast(m.rt.app.runtime, uint64(sender), uint64(message), ptr)
	runtime.KeepAlive(encoded)
	return m.rt.appOpError("Messages.Broadcast", status)
}

// Subscribe registers a normal message handler for one window (or app level
// when window == 0). message may be MessageAny.
func (m *MessagesAPI) Subscribe(window AppWindow, message Message, fn MessageHandler) (MessageSubscription, error) {
	if m == nil {
		return 0, runtimeInvalidError("Messages.Subscribe")
	}
	if err := m.rt.valid("Messages.Subscribe"); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: "Messages.Subscribe", Status: StatusInvalidArgument, Message: "message handler is nil"}
	}
	cbID := m.rt.addCallback(&messageHandlerEntry{fn: fn})
	raw := cabi.AppMessageSubscriptionDesc{
		StructSize: cabi.SizeofAppMessageSubscriptionDesc,
		Window:     uint64(window),
		Message:    uint64(message),
		Callback:   messageCB,
		User:       cbID,
	}
	var out uint64
	status := m.rt.app.api.AppMessageSubscribe(m.rt.app.runtime, &raw, &out)
	if status != cabi.OK {
		m.rt.removeCallback(cbID)
		return 0, m.rt.appOpError("Messages.Subscribe", status)
	}
	sub := MessageSubscription(out)
	m.mu.Lock()
	m.subCB[sub] = messageSubRef{cbID: cbID, window: window}
	m.mu.Unlock()
	return sub, nil
}

// SubscribeRequests registers a request handler. Ordinary subscriptions never
// observe requests and request handlers never observe normal messages.
func (m *MessagesAPI) SubscribeRequests(window AppWindow, message Message, fn RequestHandler) (MessageSubscription, error) {
	if m == nil {
		return 0, runtimeInvalidError("Messages.SubscribeRequests")
	}
	if err := m.rt.valid("Messages.SubscribeRequests"); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: "Messages.SubscribeRequests", Status: StatusInvalidArgument, Message: "request handler is nil"}
	}
	cbID := m.rt.addCallback(&requestHandlerEntry{fn: fn})
	raw := cabi.AppMessageRequestSubscriptionDesc{
		StructSize: cabi.SizeofAppMessageRequestSubDesc,
		Window:     uint64(window),
		Message:    uint64(message),
		Callback:   messageRequestCB,
		User:       cbID,
	}
	var out uint64
	status := m.rt.app.api.AppMessageSubscribeRequests(m.rt.app.runtime, &raw, &out)
	if status != cabi.OK {
		m.rt.removeCallback(cbID)
		return 0, m.rt.appOpError("Messages.SubscribeRequests", status)
	}
	sub := MessageSubscription(out)
	m.mu.Lock()
	m.subCB[sub] = messageSubRef{cbID: cbID, window: window}
	m.mu.Unlock()
	return sub, nil
}

// Unsubscribe removes a normal or request subscription.
func (m *MessagesAPI) Unsubscribe(sub MessageSubscription) error {
	if m == nil {
		return runtimeInvalidError("Messages.Unsubscribe")
	}
	if err := m.rt.valid("Messages.Unsubscribe"); err != nil {
		return err
	}
	status := m.rt.app.api.AppMessageUnsubscribe(m.rt.app.runtime, uint64(sub))
	if status != cabi.OK {
		return m.rt.appOpError("Messages.Unsubscribe", status)
	}
	m.mu.Lock()
	ref, ok := m.subCB[sub]
	delete(m.subCB, sub)
	m.mu.Unlock()
	if ok {
		m.rt.removeCallback(ref.cbID)
	}
	return nil
}

// Request queues one asynchronous request. Delivery and the Reply callback
// both happen on the owner thread through Pump/PumpMessages.
func (m *MessagesAPI) Request(req MessageRequest) (Request, error) {
	if m == nil {
		return 0, runtimeInvalidError("Messages.Request")
	}
	if err := m.rt.valid("Messages.Request"); err != nil {
		return 0, err
	}
	if req.Reply == nil {
		return 0, &Error{Op: "Messages.Request", Status: StatusInvalidArgument, Message: "reply callback is nil"}
	}
	entry := &replyHandlerEntry{fn: req.Reply, api: m}
	cbID := m.rt.addCallback(entry)
	var encoded encodedValue
	var payload *cabi.Value
	if req.Payload != nil {
		encoded = encodeValue(*req.Payload)
		payload = &encoded.raw
	}
	raw := cabi.AppMessageRequestDesc{
		StructSize: cabi.SizeofAppMessageRequestDesc,
		Sender:     uint64(req.Sender),
		Target:     uint64(req.Target),
		Message:    uint64(req.Message),
		Payload:    payload,
		Reply:      messageReplyCB,
		User:       cbID,
	}
	var out uint64
	status := m.rt.app.api.AppMessageRequest(m.rt.app.runtime, &raw, &out)
	runtime.KeepAlive(encoded)
	if status != cabi.OK {
		m.rt.removeCallback(cbID)
		return 0, m.rt.appOpError("Messages.Request", status)
	}
	request := Request(out)
	entry.request = request
	m.mu.Lock()
	m.reqCB[request] = requestRef{cbID: cbID, sender: req.Sender, target: req.Target}
	m.mu.Unlock()
	return request, nil
}

// Reply queues exactly one reply for a pending request.
func (m *MessagesAPI) Reply(request Request, status Status, payload *Value) error {
	if m == nil {
		return runtimeInvalidError("Messages.Reply")
	}
	if err := m.rt.valid("Messages.Reply"); err != nil {
		return err
	}
	var encoded encodedValue
	var ptr *cabi.Value
	if payload != nil {
		encoded = encodeValue(*payload)
		ptr = &encoded.raw
	}
	callStatus := m.rt.app.api.AppMessageReply(m.rt.app.runtime, uint64(request), int32(status), ptr)
	runtime.KeepAlive(encoded)
	return m.rt.appOpError("Messages.Reply", callStatus)
}

// CancelRequest cancels a pending request without delivering a reply callback.
func (m *MessagesAPI) CancelRequest(request Request) error {
	if m == nil {
		return runtimeInvalidError("Messages.CancelRequest")
	}
	if err := m.rt.valid("Messages.CancelRequest"); err != nil {
		return err
	}
	status := m.rt.app.api.AppMessageCancelRequest(m.rt.app.runtime, uint64(request))
	if status != cabi.OK {
		return m.rt.appOpError("Messages.CancelRequest", status)
	}
	m.mu.Lock()
	ref, ok := m.reqCB[request]
	delete(m.reqCB, request)
	m.mu.Unlock()
	if ok {
		m.rt.removeCallback(ref.cbID)
	}
	return nil
}

// Pump processes at most max queued message records (requests and replies
// count as records; 0 processes none). It returns the delivered record count.
func (m *MessagesAPI) Pump(max int) (int, error) {
	if m == nil {
		return 0, runtimeInvalidError("Messages.Pump")
	}
	if err := m.rt.valid("Messages.Pump"); err != nil {
		return 0, err
	}
	if max < 0 {
		return 0, &Error{Op: "Messages.Pump", Status: StatusInvalidArgument, Message: "max message count is negative"}
	}
	var delivered uint32
	status := m.rt.app.api.AppPumpMessages(m.rt.app.runtime, uint32(max), &delivered)
	return int(delivered), m.rt.appOpError("Messages.Pump", status)
}

// forgetRequest drops a delivered request's bookkeeping without touching the
// already-taken callback entry.
func (m *MessagesAPI) forgetRequest(request Request) {
	if m == nil {
		return
	}
	m.mu.Lock()
	delete(m.reqCB, request)
	m.mu.Unlock()
}

// cleanupWindow releases Go callback closures for subscriptions and requester
// callbacks that the native window unregister has removed/canceled.
func (m *MessagesAPI) cleanupWindow(window AppWindow) {
	if m == nil || window == 0 {
		return
	}
	m.mu.Lock()
	var ids []uintptr
	for sub, ref := range m.subCB {
		if ref.window == window {
			ids = append(ids, ref.cbID)
			delete(m.subCB, sub)
		}
	}
	for req, ref := range m.reqCB {
		if ref.sender == window {
			ids = append(ids, ref.cbID)
			delete(m.reqCB, req)
		}
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.rt.removeCallback(id)
	}
}
