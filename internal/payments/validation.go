package payments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ValidateAccountName resolves the registered account holder through
// XentriPay's authenticated account-validation endpoint. The merchant key
// remains server-side and the returned name is never accepted from the browser.
func (c *Client) ValidateAccountName(ctx context.Context, localPhone, providerID string) (string, error) {
	if !c.Enabled() {
		return "", ErrDisabled
	}
	payload, err := json.Marshal(map[string]string{
		"accountNumber": localPhone,
		"bankId":        providerID,
	})
	if err != nil {
		return "", err
	}
	var out map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/payment-requests/validate-name", payload, &out); err != nil {
		return "", err
	}
	name := validationAccountName(out)
	if len([]rune(name)) < 2 || len([]rune(name)) > 120 {
		return "", errors.New("xentripay: account name was not returned")
	}
	return name, nil
}

// ValidateRWMobile tries the likely network first and then the other supported
// Rwandan mobile-money provider. The fallback also handles number portability.
func (c *Client) ValidateRWMobile(ctx context.Context, localPhone string) (string, error) {
	providers := []string{"63510", "63514"} // MTN Mobile Money, Airtel Rwanda
	if strings.HasPrefix(localPhone, "072") || strings.HasPrefix(localPhone, "073") {
		providers[0], providers[1] = providers[1], providers[0]
	}
	var last error
	for _, providerID := range providers {
		name, err := c.ValidateAccountName(ctx, localPhone, providerID)
		if err == nil {
			return name, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("xentripay: mobile account could not be validated")
	}
	return "", last
}

func validationAccountName(value any) string {
	m, ok := value.(map[string]any)
	if !ok {
		if s, ok := value.(string); ok {
			return strings.TrimSpace(s)
		}
		return ""
	}
	for _, key := range []string{
		"registeredName", "validatedAccountName", "accountName", "account_name",
		"customerName", "customer_name", "name",
	} {
		if s, ok := m[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	for _, key := range []string{"data", "result", "account", "beneficiary"} {
		if nested, exists := m[key]; exists {
			if name := validationAccountName(nested); name != "" {
				return name
			}
		}
	}
	return ""
}
