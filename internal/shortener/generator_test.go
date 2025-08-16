package shortener

import "testing"

func TestRandomCodeLength(t *testing.T) {
    c, err := RandomCode(8)
    if err != nil { t.Fatalf("err: %v", err) }
    if len(c) != 8 { t.Fatalf("expected 8, got %d", len(c)) }
}

func TestCustomCodeValidation(t *testing.T) {
    if !IsValidCustomCode("abc-DEF_1234") { t.Fatal("expected valid") }
    if IsValidCustomCode("bad space") { t.Fatal("expected invalid") }
}
