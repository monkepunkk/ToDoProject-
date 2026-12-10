package storage

import (
	"testing"
)

func TestAddEvent(t *testing.T) {
	Events = nil
	NextEventID = 1

	AddEvent("Добавить лук", true, "")

	if len(Events) != 1 {
		t.Errorf("Ожидалось 1 событие, получено %d", len(Events))
	}

	event := Events[0]

	if event.ID != 1 {
		t.Errorf("Ожидался ID 1, получен %d", event.ID)
	}

	if event.Input != "Добавить лук" {
		t.Errorf("Неверный Input: %s", event.Input)
	}

	if event.Success != true {
		t.Errorf("Ожидался Success true")
	}
}
