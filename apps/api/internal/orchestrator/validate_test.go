package orchestrator

import (
	"strings"
	"testing"

	"github.com/emargo/api/internal/models"
)

func TestValidateRequest_countsRunesNotBytes(t *testing.T) {
	text := strings.Repeat("あ", 5000)
	req := models.CheckRequest{
		Mode: models.ModeCustomerReview,
		Text: text,
	}
	if err := ValidateRequest(&req); err != nil {
		t.Fatalf("5000 Japanese runes should pass, got %v", err)
	}

	req.Text = strings.Repeat("あ", 10001)
	if err := ValidateRequest(&req); err == nil || err.Error() != "text too long" {
		t.Fatalf("10001 runes should fail with text too long, got %v", err)
	}
}
