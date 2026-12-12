package realtime

import "sync"

type Envelope struct {
	Name    string
	Payload any
}

type Subscriber struct {
	sessionID int
	ch        chan Envelope
	closeOnce sync.Once
}

func (s *Subscriber) C() <-chan Envelope {
	return s.ch
}

func (s *Subscriber) close() {
	s.closeOnce.Do(func() {
		close(s.ch)
	})
}

type Hub struct {
	mu        sync.RWMutex
	subs      map[int]map[*Subscriber]struct{}
	bySession map[int]map[*Subscriber]struct{}
	buf       int
}

func NewHub(buf int) *Hub {
	return &Hub{
		subs:      make(map[int]map[*Subscriber]struct{}),
		bySession: make(map[int]map[*Subscriber]struct{}),
		buf:       buf,
	}
}

func (h *Hub) Attach(identityID, sessionID int) (*Subscriber, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()

	sub := &Subscriber{
		sessionID: sessionID,
		ch:        make(chan Envelope, h.buf),
	}
	if h.subs[identityID] == nil {
		h.subs[identityID] = make(map[*Subscriber]struct{})
	}
	h.subs[identityID][sub] = struct{}{}

	if sessionID > 0 {
		if h.bySession[sessionID] == nil {
			h.bySession[sessionID] = make(map[*Subscriber]struct{})
		}
		h.bySession[sessionID][sub] = struct{}{}
	}

	return sub, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.removeLocked(identityID, sub)
	}
}

func (h *Hub) removeLocked(identityID int, sub *Subscriber) {
	if set, ok := h.subs[identityID]; ok {
		delete(set, sub)
		if len(set) == 0 {
			delete(h.subs, identityID)
		}
	}
	if sub.sessionID > 0 {
		if set, ok := h.bySession[sub.sessionID]; ok {
			delete(set, sub)
			if len(set) == 0 {
				delete(h.bySession, sub.sessionID)
			}
		}
	}
}

func (h *Hub) DisconnectSession(sessionID int) {
	if sessionID <= 0 {
		return
	}

	h.mu.Lock()
	var toClose []*Subscriber
	for sub := range h.bySession[sessionID] {
		toClose = append(toClose, sub)
	}
	delete(h.bySession, sessionID)
	for id, set := range h.subs {
		for _, sub := range toClose {
			delete(set, sub)
		}
		if len(set) == 0 {
			delete(h.subs, id)
		}
	}
	h.mu.Unlock()

	for _, sub := range toClose {
		sub.close()
	}
}

func (h *Hub) DisconnectIdentity(identityID, exceptSessionID int) {
	h.mu.Lock()
	var toClose []*Subscriber
	for sub := range h.subs[identityID] {
		if exceptSessionID > 0 && sub.sessionID == exceptSessionID {
			continue
		}
		toClose = append(toClose, sub)
	}
	for _, sub := range toClose {
		h.removeLocked(identityID, sub)
	}
	h.mu.Unlock()

	for _, sub := range toClose {
		sub.close()
	}
}

func (h *Hub) Send(identityIDs []int, e Envelope) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range identityIDs {
		for s := range h.subs[id] {
			select {
			case s.ch <- e:
			default:
			}
		}
	}
}

func (h *Hub) Close() {
	h.mu.Lock()
	var toClose []*Subscriber
	for id, subs := range h.subs {
		for s := range subs {
			toClose = append(toClose, s)
		}
		delete(h.subs, id)
	}
	clear(h.bySession)
	h.mu.Unlock()

	for _, s := range toClose {
		s.close()
	}
}
