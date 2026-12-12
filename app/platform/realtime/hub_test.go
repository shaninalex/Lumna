package realtime

import "testing"

func TestHub_DetachKeepsOtherConnections(t *testing.T) {
	h := NewHub(1)
	_, detachA := h.Attach(1, 10)
	b, detachB := h.Attach(1, 11)
	defer detachB()

	detachA()
	h.Send([]int{1}, Envelope{Name: "x"})

	select {
	case e := <-b.C():
		if e.Name != "x" {
			t.Fatalf("unexpected envelope: %+v", e)
		}
	default:
		t.Fatal("second subscriber got nothing after the first detached")
	}
}

func TestHub_SendsToEveryConnection(t *testing.T) {
	h := NewHub(1)
	a, _ := h.Attach(1, 10)
	b, _ := h.Attach(1, 11)

	h.Send([]int{1}, Envelope{Name: "x"})

	for i, s := range []*Subscriber{a, b} {
		select {
		case <-s.C():
		default:
			t.Fatalf("subscriber %d got nothing", i)
		}
	}
}

func TestHub_DisconnectSessionClosesOnlyTargetSession(t *testing.T) {
	h := NewHub(1)
	a, _ := h.Attach(1, 10)
	b, _ := h.Attach(1, 20)

	h.DisconnectSession(10)

	if _, ok := <-a.C(); ok {
		t.Fatal("expected session 10 channel to be closed")
	}

	h.Send([]int{1}, Envelope{Name: "ping"})
	select {
	case e, ok := <-b.C():
		if !ok || e.Name != "ping" {
			t.Fatalf("expected session 20 to stay open, got (%+v, %v)", e, ok)
		}
	default:
		t.Fatal("session 20 did not receive message")
	}
}

func TestHub_DisconnectIdentityRespectsExceptSession(t *testing.T) {
	h := NewHub(1)
	keep, _ := h.Attach(1, 10)
	drop, _ := h.Attach(1, 20)

	h.DisconnectIdentity(1, 10)

	if _, ok := <-drop.C(); ok {
		t.Fatal("expected session 20 to be closed")
	}

	h.Send([]int{1}, Envelope{Name: "still-here"})
	select {
	case e, ok := <-keep.C():
		if !ok || e.Name != "still-here" {
			t.Fatalf("expected session 10 to stay open, got (%+v, %v)", e, ok)
		}
	default:
		t.Fatal("session 10 did not receive message")
	}
}
