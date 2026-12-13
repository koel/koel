package values

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"
)

// LicenseInstance is one activation of a license.
type LicenseInstance struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func (instance *LicenseInstance) UnmarshalJSON(data []byte) error {
	type stored LicenseInstance
	var decoded stored
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	if timestamp, ok := ParseAPITimestamp(decoded.CreatedAt); ok {
		decoded.CreatedAt = timestamp.UTC().Format(time.DateTime)
	}
	*instance = LicenseInstance(decoded)

	return nil
}

// LicenseMeta is who bought the license. Lemon Squeezy gives a numeric customer ID, Polar a UUID.
type LicenseMeta struct {
	CustomerID    string `json:"customer_id"`
	CustomerName  string `json:"customer_name"`
	CustomerEmail string `json:"customer_email"`
}

func (meta *LicenseMeta) UnmarshalJSON(data []byte) error {
	var decoded struct {
		CustomerID    jsontext.Value `json:"customer_id"`
		CustomerName  string         `json:"customer_name"`
		CustomerEmail string         `json:"customer_email"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	customerID := string(decoded.CustomerID)
	if decoded.CustomerID.Kind() == '"' {
		if err := json.Unmarshal(decoded.CustomerID, &customerID); err != nil {
			return err
		}
	}

	*meta = LicenseMeta{CustomerID: customerID, CustomerName: decoded.CustomerName, CustomerEmail: decoded.CustomerEmail}

	return nil
}

// ParseAPITimestamp parses an API timestamp; one without an offset is UTC.
func ParseAPITimestamp(value string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", time.DateTime} {
		if timestamp, err := time.Parse(layout, value); err == nil {
			return timestamp, true
		}
	}

	return time.Time{}, false
}
