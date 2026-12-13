package book

import "testing"

func TestCountStats(t *testing.T) {
	words, chars := CountStats("Привет, мир!\nЭто книга.")
	if words != 4 {
		t.Fatalf("words = %d, want 4", words)
	}
	if chars != len([]rune("Привет,мир!Этокнига.")) {
		t.Fatalf("chars = %d, want %d", chars, len([]rune("Привет,мир!Этокнига.")))
	}
	if w, c := CountStats("   \n\t "); w != 0 || c != 0 {
		t.Fatalf("blank = %d, %d", w, c)
	}
}
