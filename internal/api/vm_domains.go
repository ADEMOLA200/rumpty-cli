package api

import "context"

type VMCustomDomain struct {
	UID             string `json:"uid"`
	VMUID           string `json:"vm_uid,omitempty"`
	VMAppUID        string `json:"vm_app_uid,omitempty"`
	DomainName      string `json:"domain_name"`
	Status          string `json:"status"`
	VerificationTXT string `json:"verification_txt"`
	LastError       string `json:"last_error,omitempty"`
	CreatedAt       string `json:"created_at"`
}

func (c *Client) ListVMCustomDomains(ctx context.Context, workspace, vmUID string) ([]VMCustomDomain, error) {
	domains := []VMCustomDomain{}
	if err := c.getWithOptions(ctx, vmPath(vmUID, "domains"), &domains, workspaceRequestOptions(workspace, "")); err != nil {
		return nil, err
	}
	return domains, nil
}
