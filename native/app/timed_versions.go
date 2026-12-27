package app

import (
	"fmt"
	"sync"
	"time"

	"levnote.local/native/core/document"
	"levnote.local/native/core/text"
	"levnote.local/native/ui/editor"
)

const (
	timedVersionPeriod = 5 * time.Minute
	timedVersionRetry  = 15 * time.Second
)

type timedVersionCandidate struct {
	path     string
	doc      *document.Document
	input    *editor.Editor
	buffer   *text.Buffer
	baseline text.BaselineID
	due      time.Time
}

// The UI owns document inspection. The lock protects timer and job lifetimes
// across Shutdown. No timer callback or disk write reads the live document.
type timedVersionState struct {
	mu         sync.Mutex
	candidates map[*Tab]*timedVersionCandidate
	timer      autosaveTimer
	due        time.Time
	request    uint64
	job        *timedVersionJob
}

type timedVersionJob struct {
	done chan struct{}
	err  error
}

func (a *App) timedVersionNow() time.Time {
	if h := a.timedVersionHooks; h != nil && h.now != nil {
		return h.now()
	}
	return time.Now()
}

func timedVersionSource(t *Tab) bool {
	return versionSource(t) && !t.Doc.ReadOnly && t.Editor != nil && t.Doc.Buffer != nil && t.Editor.Buffer == t.Doc.Buffer
}

func (a *App) noteTimedVersionEdit(t *Tab) {
	if !a.timedVersions || a.restoring || a.shuttingDown.Load() || !timedVersionSource(t) || !a.tabIsOpen(t) {
		return
	}
	if !t.Doc.Dirty() {
		a.cancelTimedVersion(t)
		return
	}
	baseline := t.Doc.Buffer.ChangeStamp().BaselineID
	due := a.timedVersionNow().Add(timedVersionPeriod)
	s := &a.timedVersionState
	s.mu.Lock()
	if a.shuttingDown.Load() {
		s.mu.Unlock()
		return
	}
	if c := s.candidates[t]; c != nil && c.path == t.Doc.Path && c.doc == t.Doc && c.input == t.Editor &&
		c.buffer == t.Doc.Buffer && c.baseline == baseline {
		s.mu.Unlock()
		return
	}
	if s.candidates == nil {
		s.candidates = make(map[*Tab]*timedVersionCandidate)
	}
	s.candidates[t] = &timedVersionCandidate{
		path: t.Doc.Path, doc: t.Doc, input: t.Editor, buffer: t.Doc.Buffer, baseline: baseline, due: due,
	}
	s.mu.Unlock()
	a.scheduleTimedVersion()
}

func (a *App) timedVersionFor(t *Tab) *timedVersionCandidate {
	s := &a.timedVersionState
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.candidates[t]
}

func (a *App) cancelTimedVersion(t *Tab) {
	s := &a.timedVersionState
	s.mu.Lock()
	delete(s.candidates, t)
	s.mu.Unlock()
	a.scheduleTimedVersion()
}

func (a *App) cancelTimedVersions() {
	s := &a.timedVersionState
	s.mu.Lock()
	old := s.timer
	s.candidates, s.timer, s.due = nil, nil, time.Time{}
	s.request++
	s.mu.Unlock()
	if old != nil {
		old.Stop()
	}
}

func (a *App) scheduleTimedVersion() {
	var dispatch func(func())
	after := func(delay time.Duration, fn func()) autosaveTimer { return time.AfterFunc(delay, fn) }
	if h := a.timedVersionHooks; h != nil {
		if h.afterFunc == nil || h.dispatch == nil {
			return
		}
		after, dispatch = h.afterFunc, h.dispatch
	} else if window := a.Window; window != nil {
		dispatch = window.Update
	} else {
		return
	}
	now := a.timedVersionNow()
	s := &a.timedVersionState
	s.mu.Lock()
	var due time.Time
	if a.timedVersions && !a.shuttingDown.Load() && s.job == nil {
		for _, c := range s.candidates {
			if due.IsZero() || c.due.Before(due) {
				due = c.due
			}
		}
	}
	if s.due.Equal(due) {
		s.mu.Unlock()
		return
	}
	old := s.timer
	s.timer, s.due = nil, due
	s.request++
	request := s.request
	s.mu.Unlock()
	if old != nil {
		old.Stop()
	}
	if due.IsZero() {
		return
	}
	timer := after(max(time.Duration(0), due.Sub(now)), func() {
		dispatch(func() { a.deliverTimedVersion(request, dispatch) })
	})
	s.mu.Lock()
	current := s.request == request && !s.due.IsZero() && !a.shuttingDown.Load()
	if current {
		s.timer = timer
	}
	s.mu.Unlock()
	if !current && timer != nil {
		timer.Stop()
	}
}

func (a *App) deliverTimedVersion(request uint64, dispatch func(func())) {
	if a.shuttingDown.Load() {
		return
	}
	s := &a.timedVersionState
	s.mu.Lock()
	if s.request != request || s.due.IsZero() || s.job != nil {
		s.mu.Unlock()
		return
	}
	s.timer, s.due = nil, time.Time{}
	s.mu.Unlock()
	now := a.timedVersionNow()
	for _, t := range a.Tabs {
		if a.tryTimedVersion(t, now, dispatch) {
			break
		}
	}
	a.scheduleTimedVersion()
}

func (a *App) tryTimedVersion(t *Tab, now time.Time, dispatch func(func())) bool {
	s := &a.timedVersionState
	s.mu.Lock()
	c := s.candidates[t]
	if c == nil || now.Before(c.due) || !a.timedVersions || a.shuttingDown.Load() || s.job != nil {
		s.mu.Unlock()
		return false
	}
	if !timedVersionSource(t) || t.Doc.Path != c.path || t.Doc != c.doc || t.Editor != c.input ||
		t.Doc.Buffer != c.buffer || c.buffer.ChangeStamp().BaselineID != c.baseline {
		delete(s.candidates, t)
		s.mu.Unlock()
		return false
	}
	if a.modalDepth > 0 || t.Saving || c.input.InputActionError() != nil {
		c.due = now.Add(timedVersionRetry)
		s.mu.Unlock()
		return false
	}
	delete(s.candidates, t)
	if !c.doc.Dirty() {
		s.mu.Unlock()
		return false
	}
	write, err := c.doc.PrepareTimedVersion(a.configDir, now)
	if err != nil {
		s.mu.Unlock()
		a.report(fmt.Errorf("%s：未能保留定时版本：%w", c.path, err))
		return false
	}
	job := &timedVersionJob{done: make(chan struct{})}
	s.job = job
	s.mu.Unlock()
	go func() {
		if err := write(); err != nil {
			job.err = fmt.Errorf("%s：未能保留定时版本：%w", c.path, err)
		}
		close(job.done)
		if !a.shuttingDown.Load() {
			dispatch(func() { a.finishTimedVersion(job) })
		}
	}()
	return true
}

func (a *App) finishTimedVersion(job *timedVersionJob) {
	s := &a.timedVersionState
	s.mu.Lock()
	if s.job != job || a.shuttingDown.Load() {
		s.mu.Unlock()
		return
	}
	s.job = nil
	s.mu.Unlock()
	a.report(job.err)
	a.scheduleTimedVersion()
}

func (a *App) joinTimedVersion() {
	s := &a.timedVersionState
	s.mu.Lock()
	job := s.job
	s.job = nil
	s.mu.Unlock()
	if job != nil {
		<-job.done
		a.report(job.err)
	}
}
