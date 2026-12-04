package resources

import "encoding/json"

// ServiceAccount represents an org-owned account with explicit space entitlements.
type ServiceAccount struct {
	GUID              string           `json:"guid,omitempty"`
	Name              string           `json:"name"`
	Description       string           `json:"description,omitempty"`
	ClientID          string           `json:"client_id,omitempty"`
	CertificateDNSSAN string           `json:"certificate_dns_san,omitempty"`
	Enabled           bool             `json:"enabled,omitempty"`
	Status            string           `json:"status,omitempty"`
	Relationships     Relationships    `json:"relationships,omitempty"`
	EntitledSpaces    RelationshipList `json:"-"`
	ReuseName         bool             `json:"-"`
}

func (account *ServiceAccount) UnmarshalJSON(data []byte) error {
	type alias ServiceAccount
	var response struct {
		*alias
		Relationships map[string]json.RawMessage `json:"relationships"`
	}
	var decoded ServiceAccount
	response.alias = (*alias)(&decoded)
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}
	if spaces, ok := response.Relationships["spaces"]; ok {
		if err := json.Unmarshal(spaces, &decoded.EntitledSpaces); err != nil {
			return err
		}
		delete(response.Relationships, "spaces")
	}
	if response.Relationships != nil {
		relationships, err := json.Marshal(response.Relationships)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(relationships, &decoded.Relationships); err != nil {
			return err
		}
	}
	*account = decoded
	return nil
}
