// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"sync"
	"time"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Task is a stable owner-thread task handle (wy_app_task).
type Task uint64

// TasksAPI is the Go facade over the owner-thread task queue, delayed timers
// and injectable monotonic clock. Callbacks run only from Pump or the
// Window.Run loop on the owner thread.
type TasksAPI struct {
	rt *Runtime

	mu        sync.Mutex
	taskCB    map[Task]uintptr
	clockCBID uintptr
}

func newTasksAPI(rt *Runtime) *TasksAPI {
	return &TasksAPI{rt: rt, taskCB: make(map[Task]uintptr)}
}

func (t *TasksAPI) postTask(op string, fn func(), call func(cbID uintptr, out *uint64) int32) (Task, error) {
	if t == nil {
		return 0, runtimeInvalidError(op)
	}
	if err := t.rt.valid(op); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: op, Status: StatusInvalidArgument, Message: "task callback is nil"}
	}
	cbID := t.rt.addCallback(&taskCallbackEntry{fn: fn})
	var out uint64
	status := call(cbID, &out)
	if status != cabi.OK {
		t.rt.removeCallback(cbID)
		return 0, t.rt.appOpError(op, status)
	}
	task := Task(out)
	t.mu.Lock()
	t.taskCB[task] = cbID
	t.mu.Unlock()
	return task, nil
}

// Post queues an app-scoped immediate task. Posting is thread-safe in the
// native ABI; callbacks run on the owner thread during a pump.
func (t *TasksAPI) Post(fn func()) (Task, error) {
	if t == nil {
		return 0, runtimeInvalidError("Tasks.Post")
	}
	return t.postTask("Tasks.Post", fn, func(cbID uintptr, out *uint64) int32 {
		return t.rt.app.api.AppPostTask(t.rt.app.runtime, taskCB, cbID, out)
	})
}

// PostForWindow queues an immediate task owned by a registered runtime window.
func (t *TasksAPI) PostForWindow(window AppWindow, fn func()) (Task, error) {
	if t == nil {
		return 0, runtimeInvalidError("Tasks.PostForWindow")
	}
	if err := t.rt.valid("Tasks.PostForWindow"); err != nil {
		return 0, err
	}
	return t.postTask("Tasks.PostForWindow", fn, func(cbID uintptr, out *uint64) int32 {
		return t.rt.app.api.AppPostTaskForWindow(t.rt.app.runtime, uint64(window), taskCB, cbID, out)
	})
}

func durationToDelayNS(op string, delay time.Duration) (uint64, error) {
	if delay < 0 {
		return 0, &Error{Op: op, Status: StatusInvalidArgument, Message: "task delay must not be negative"}
	}
	return uint64(delay), nil
}

// PostAfter queues an owner-thread delayed task. window 0 is app scope; a
// nonzero window must be registered. Delays use the runtime clock and never
// sleep the owner thread.
func (t *TasksAPI) PostAfter(window AppWindow, delay time.Duration, fn func()) (Task, error) {
	if t == nil {
		return 0, runtimeInvalidError("Tasks.PostAfter")
	}
	if err := t.rt.valid("Tasks.PostAfter"); err != nil {
		return 0, err
	}
	delayNS, err := durationToDelayNS("Tasks.PostAfter", delay)
	if err != nil {
		return 0, err
	}
	return t.postTask("Tasks.PostAfter", fn, func(cbID uintptr, out *uint64) int32 {
		return t.rt.app.api.AppPostTaskAfter(t.rt.app.runtime, uint64(window), delayNS, taskCB, cbID, out)
	})
}

// PostForPage queues a page-scoped immediate or delayed task. Page teardown
// cancels queued tasks; a running page task blocks page disposal with BUSY.
func (t *TasksAPI) PostForPage(page Page, delay time.Duration, fn func()) (Task, error) {
	if t == nil {
		return 0, runtimeInvalidError("Tasks.PostForPage")
	}
	if err := t.rt.valid("Tasks.PostForPage"); err != nil {
		return 0, err
	}
	delayNS, err := durationToDelayNS("Tasks.PostForPage", delay)
	if err != nil {
		return 0, err
	}
	return t.postTask("Tasks.PostForPage", fn, func(cbID uintptr, out *uint64) int32 {
		return t.rt.app.api.AppPostTaskForPage(t.rt.app.runtime, uint64(page), delayNS, taskCB, cbID, out)
	})
}

// Cancel cancels a queued task. A running task returns StatusBusy.
func (t *TasksAPI) Cancel(task Task) error {
	if t == nil {
		return runtimeInvalidError("Tasks.Cancel")
	}
	if err := t.rt.valid("Tasks.Cancel"); err != nil {
		return err
	}
	status := t.rt.app.api.AppCancelTask(t.rt.app.runtime, uint64(task))
	if status != cabi.OK {
		return t.rt.appOpError("Tasks.Cancel", status)
	}
	t.mu.Lock()
	cbID := t.taskCB[task]
	delete(t.taskCB, task)
	t.mu.Unlock()
	t.rt.removeCallback(cbID)
	return nil
}

// Pump runs at most max ready tasks (0 runs none) and returns the run count.
func (t *TasksAPI) Pump(max int) (int, error) {
	if t == nil {
		return 0, runtimeInvalidError("Tasks.Pump")
	}
	if err := t.rt.valid("Tasks.Pump"); err != nil {
		return 0, err
	}
	if max < 0 {
		return 0, &Error{Op: "Tasks.Pump", Status: StatusInvalidArgument, Message: "max task count is negative"}
	}
	var ran uint32
	status := t.rt.app.api.AppPumpTasks(t.rt.app.runtime, uint32(max), &ran)
	return int(ran), t.rt.appOpError("Tasks.Pump", status)
}

// Now returns the runtime monotonic clock in nanoseconds.
func (t *TasksAPI) Now() uint64 {
	if t == nil || t.rt == nil || t.rt.valid("Tasks.Now") != nil {
		return 0
	}
	return t.rt.app.api.AppNowNS(t.rt.app.runtime)
}

// SetClock installs a deterministic clock function for tests/tools. Passing nil
// restores the native steady clock. Replacing the clock is rejected with BUSY
// while timed tasks are pending.
func (t *TasksAPI) SetClock(fn func() uint64) error {
	if t == nil {
		return runtimeInvalidError("Tasks.SetClock")
	}
	if err := t.rt.valid("Tasks.SetClock"); err != nil {
		return err
	}
	var newID uintptr
	if fn != nil {
		newID = t.rt.addCallback(&clockCallbackEntry{fn: fn})
	}
	var status int32
	if newID == 0 {
		status = t.rt.app.api.AppSetClock(t.rt.app.runtime, 0, 0)
	} else {
		status = t.rt.app.api.AppSetClock(t.rt.app.runtime, clockCB, newID)
	}
	if status != cabi.OK {
		t.rt.removeCallback(newID)
		return t.rt.appOpError("Tasks.SetClock", status)
	}
	t.mu.Lock()
	oldID := t.clockCBID
	t.clockCBID = newID
	t.mu.Unlock()
	t.rt.removeCallback(oldID)
	return nil
}

// ClearClock restores the native steady clock.
func (t *TasksAPI) ClearClock() error { return t.SetClock(nil) }
