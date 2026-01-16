package encoder

import "testing"

func TestSimpleTag(t *testing.T) {
	enc := New()
	enc.AddTag("00", "01")

	expected := "000201"
	if enc.String() != expected {
		t.Fatalf("expected %s, got %s", expected, enc.String())
	}
}

func TestSubTag(t *testing.T) {
	enc := New()

	enc.PrepareSub("26")
	enc.AddSubTag("00", "ID.CO.QRIS")
	enc.AddSubTag("01", "12345")
	enc.FinishSub()

	result := enc.String()
	expected := "26230010ID.CO.QRIS010512345"

	if result != expected {
		t.Fatalf("expected %s, got %s", expected, result)
	}
}

