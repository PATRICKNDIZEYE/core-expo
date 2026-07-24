package handlers

import (
	"testing"

	"github.com/patrickndizeye/expo-hub/internal/assistant"
	"github.com/patrickndizeye/expo-hub/internal/db"
)

func TestRankAssistantCataloguePrefersMatchingLiveProduct(t *testing.T) {
	entries := []db.AssistantCatalogueEntry{
		{Booth: "A1", Name: "Unrelated Company", Products: []string{"Office chairs"}},
		{Booth: "G17", Name: "Inyange Industries", Products: []string{"Inyange Orange Juice"}},
	}
	got := rankAssistantCatalogue(entries, "Where can I find Inyange juice?", 2)
	if len(got) != 2 || got[0].Booth != "G17" {
		t.Fatalf("ranked = %#v", got)
	}
}

func TestValidAssistantMessagesLimitsAndKeepsLatestConversation(t *testing.T) {
	messages := make([]assistant.Message, 0, 10)
	for i := 0; i < 5; i++ {
		messages = append(messages,
			assistant.Message{Role: "user", Content: "question"},
			assistant.Message{Role: "assistant", Content: "answer"},
		)
	}
	got, question, ok := validAssistantMessages(messages)
	if !ok || len(got) != 8 || question != "question" {
		t.Fatalf("ok=%v len=%d question=%q", ok, len(got), question)
	}
}
