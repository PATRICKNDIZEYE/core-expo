package handlers

import "testing"

func TestLocalizeDrawMessage(t *testing.T) {
	message := "Email verified. Complete one verified task to unlock your official ticket."
	if got := localizeDrawMessage("rw", message); got != "Email yawe yemejwe. Kora kimwe mu bisabwa kandi kigenzurwe kugira ngo ubone itike yawe." {
		t.Fatalf("rw message = %q", got)
	}
	if got := localizeDrawMessage("fr", message); got != "E-mail vérifié. Effectuez une action vérifiable pour obtenir votre billet officiel." {
		t.Fatalf("fr message = %q", got)
	}
	if got := localizeDrawMessage("en", message); got != message {
		t.Fatalf("en message = %q", got)
	}
}

func TestLocalizeDrawMessageLeavesUnknownCopyAlone(t *testing.T) {
	const message = "Prize details supplied by organiser"
	if got := localizeDrawMessage("rw", message); got != message {
		t.Fatalf("unknown message = %q", got)
	}
}
