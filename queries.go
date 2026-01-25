package datapacket

import (
	"context"
	"time"
)

func (c *Client) Account(ctx context.Context) (*Account, error) {
	const query = `query { account { name email hostname createdAt } }`
	var resp struct {
		Account Account `json:"account"`
	}
	if err := c.do(ctx, query, nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Account, nil
}

func (c *Client) ErrorCodes(ctx context.Context) ([]ErrorCode, error) {
	const query = `query { errorCodes }`
	var resp struct {
		ErrorCodes []ErrorCode `json:"errorCodes"`
	}
	if err := c.do(ctx, query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.ErrorCodes, nil
}

func (c *Client) Locations(ctx context.Context) ([]Location, error) {
	const query = `query { locations { name region short identifier } }`
	var resp struct {
		Locations []Location `json:"locations"`
	}
	if err := c.do(ctx, query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Locations, nil
}

func (c *Client) OperatingSystems(ctx context.Context) ([]OperatingSystem, error) {
	const query = `query { operatingSystems { osImageId name } }`
	var resp struct {
		OperatingSystems []OperatingSystem `json:"operatingSystems"`
	}
	if err := c.do(ctx, query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.OperatingSystems, nil
}

const serverFields = `
	name alias hostname uptime powerStatus statusV2
	location { name region short identifier }
	network {
		ipAddresses { isPrimary isBgpPrefix type netMask gateway network broadcast ip cidr }
		ddosShieldLevel
		ipmi { ip username }
		hasBgp uplinkCapacity hasLinkAggregation
	}
	hardware {
		cpus { name cores threads }
		storage { size type }
		rams { size }
	}
	system {
		raid
		operatingSystem { osImageId name }
	}
	trafficPlan { name type scope bandwidth }
	tags { key value }
	billing {
		subscriptionItem {
			description price currency type
			subscriptionItemDetail {
				trafficPlan { name type scope bandwidth }
			}
		}
	}
`

func (c *Client) Server(ctx context.Context, input ServerInput) (*Server, error) {
	query := `query($input: ServerInput!) { server(input: $input) { ` + serverFields + ` } }`
	vars := map[string]any{"input": input}
	var resp struct {
		Server Server `json:"server"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Server, nil
}

func (c *Client) Servers(ctx context.Context, input *PaginatedServersInput) (*PaginatedServerResponse, error) {
	query := `query($input: PaginatedServersInput) {
		servers(input: $input) {
			entriesTotalCount pageCount currentPageIndex pageSize
			nextPageIndex previousPageIndex isLastPage isFirstPage
			entries { ` + serverFields + ` }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		Servers PaginatedServerResponse `json:"servers"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Servers, nil
}

const invoiceFields = `
	invoiceNumber
	period { from to }
	payment { status paidOn method }
	invoiceItems { description quantity unitPrice amount vatPercent currency type }
	subtotal total totalVat currency createdAt dueDate invoiceType
`

func (c *Client) Invoice(ctx context.Context, input InvoiceInput) (*Invoice, error) {
	query := `query($input: InvoiceInput!) { invoice(input: $input) { ` + invoiceFields + ` } }`
	vars := map[string]any{"input": input}
	var resp struct {
		Invoice Invoice `json:"invoice"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Invoice, nil
}

func (c *Client) Invoices(ctx context.Context, input *PaginatedInvoicesInput) (*PaginatedInvoiceResponse, error) {
	query := `query($input: PaginatedInvoicesInput) {
		invoices(input: $input) {
			entriesTotalCount pageCount currentPageIndex pageSize
			nextPageIndex previousPageIndex isLastPage isFirstPage
			entries { ` + invoiceFields + ` }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		Invoices PaginatedInvoiceResponse `json:"invoices"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Invoices, nil
}

const subscriptionFields = `
	name type subtotal currency createdAt
	billingCycle { unit quantity start }
	subscriptionItems {
		description price currency type
		subscriptionItemDetail {
			trafficPlan { name type scope bandwidth }
		}
	}
`

func (c *Client) Subscription(ctx context.Context, input SubscriptionInput) (*Subscription, error) {
	query := `query($input: SubscriptionInput!) { subscription(input: $input) { ` + subscriptionFields + ` } }`
	vars := map[string]any{"input": input}
	var resp struct {
		Subscription Subscription `json:"subscription"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Subscription, nil
}

func (c *Client) Subscriptions(ctx context.Context, input *PaginatedSubscriptionsInput) (*PaginatedSubscriptionResponse, error) {
	query := `query($input: PaginatedSubscriptionsInput) {
		subscriptions(input: $input) {
			entriesTotalCount pageCount currentPageIndex pageSize
			nextPageIndex previousPageIndex isLastPage isFirstPage
			entries { ` + subscriptionFields + ` }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		Subscriptions PaginatedSubscriptionResponse `json:"subscriptions"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Subscriptions, nil
}

func (c *Client) ProvisioningConfigurations(ctx context.Context, input *ProvisioningConfigurationsInput) ([]ProvisioningConfiguration, error) {
	const query = `query($input: ProvisioningConfigurationsInput) {
		provisioningConfigurations(input: $input) {
			configurationId memory cpuBenchmarkScore stockCount
			storage { size type }
			cpus { name cores threads }
			gpus { name memory }
			uplink { ports { capacity } }
			monthlyHwPrice { amount currency }
			dailyHwPrice { amount currency }
			location { name region short identifier }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		ProvisioningConfigurations []ProvisioningConfiguration `json:"provisioningConfigurations"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return resp.ProvisioningConfigurations, nil
}

func (c *Client) ReverseDnsRecord(ctx context.Context, input ReverseDnsRecordInput) (*ReverseDnsRecordResponse, error) {
	const query = `query($input: ReverseDnsRecordInput!) {
		reverseDnsRecord(input: $input) {
			ip { isPrimary isBgpPrefix type netMask gateway network broadcast ip cidr }
			hostname
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		ReverseDnsRecord ReverseDnsRecordResponse `json:"reverseDnsRecord"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.ReverseDnsRecord, nil
}

func (c *Client) ServerLinksConfigurationTask(ctx context.Context, input ServerLinksConfigurationTaskInput) (*ServerLinksConfigurationTask, error) {
	const query = `query($input: ServerLinksConfigurationTaskInput!) {
		serverLinksConfigurationTask(input: $input) { taskId status }
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		ServerLinksConfigurationTask *ServerLinksConfigurationTask `json:"serverLinksConfigurationTask"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return resp.ServerLinksConfigurationTask, nil
}

func (c *Client) PostInstallScripts(ctx context.Context, input *PaginatedPostInstallScriptsInput) (*PaginatedPostInstallScriptResponse, error) {
	const query = `query($input: PaginatedPostInstallScriptsInput) {
		postInstallScripts(input: $input) {
			entriesTotalCount pageCount currentPageIndex pageSize
			nextPageIndex previousPageIndex isLastPage isFirstPage
			entries { id name createdAt updatedAt content isAutoSelected }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		PostInstallScripts PaginatedPostInstallScriptResponse `json:"postInstallScripts"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.PostInstallScripts, nil
}

func (c *Client) SupportRequest(ctx context.Context, input SupportRequestInput) (*SupportRequest, error) {
	const query = `query($input: SupportRequestInput!) {
		supportRequest(input: $input) {
			id subject status createdAt updatedAt numberOfReplies lastReplyAt fullName email category
			posts { id contents createdAt email fullName postBy }
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		SupportRequest SupportRequest `json:"supportRequest"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.SupportRequest, nil
}

func (c *Client) SupportRequests(ctx context.Context, input *PaginatedSupportRequestsInput) ([]SupportRequest, error) {
	const query = `query($input: PaginatedSupportRequestsInput) {
		supportRequests(input: $input) {
			id subject status createdAt updatedAt numberOfReplies lastReplyAt fullName email category
		}
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		SupportRequests []SupportRequest `json:"supportRequests"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return resp.SupportRequests, nil
}

func (c *Client) Traffic(ctx context.Context, input TrafficInput) (*Traffic, error) {
	const query = `query($input: TrafficInput!) {
		traffic(input: $input) {
			aggregated {
				statisticsIn { average last p95 sum maximum }
				statisticsOut { average last p95 sum maximum }
			}
			perServer {
				server { name alias }
				traffic {
					statisticsIn { average last p95 sum maximum }
					statisticsOut { average last p95 sum maximum }
				}
			}
		}
	}`
	vars := map[string]any{
		"input": map[string]any{
			"from":   input.From.Format(time.RFC3339),
			"to":     input.To.Format(time.RFC3339),
			"filter": input.Filter,
		},
	}
	var resp struct {
		Traffic Traffic `json:"traffic"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.Traffic, nil
}
