package datapacket

import (
	"context"
	"iter"
)

func (c *Client) ServerIterator(ctx context.Context, filter *ServersInput) iter.Seq2[Server, error] {
	return func(yield func(Server, error) bool) {
		pageIndex := 0
		for {
			resp, err := c.Servers(ctx, &PaginatedServersInput{PageIndex: pageIndex, PageSize: 50, Filter: filter})
			if err != nil {
				yield(Server{}, err)
				return
			}
			for _, server := range resp.Entries {
				if !yield(server, nil) {
					return
				}
			}
			if resp.IsLastPage {
				return
			}
			pageIndex++
		}
	}
}

func (c *Client) InvoiceIterator(ctx context.Context, filter *InvoicesInput) iter.Seq2[Invoice, error] {
	return func(yield func(Invoice, error) bool) {
		pageIndex := 0
		for {
			resp, err := c.Invoices(ctx, &PaginatedInvoicesInput{PageIndex: pageIndex, PageSize: 50, Filter: filter})
			if err != nil {
				yield(Invoice{}, err)
				return
			}
			for _, invoice := range resp.Entries {
				if !yield(invoice, nil) {
					return
				}
			}
			if resp.IsLastPage {
				return
			}
			pageIndex++
		}
	}
}

func (c *Client) SubscriptionIterator(ctx context.Context, filter *SubscriptionsInput) iter.Seq2[Subscription, error] {
	return func(yield func(Subscription, error) bool) {
		pageIndex := 0
		for {
			resp, err := c.Subscriptions(ctx, &PaginatedSubscriptionsInput{PageIndex: pageIndex, PageSize: 50, Filter: filter})
			if err != nil {
				yield(Subscription{}, err)
				return
			}
			for _, sub := range resp.Entries {
				if !yield(sub, nil) {
					return
				}
			}
			if resp.IsLastPage {
				return
			}
			pageIndex++
		}
	}
}

func (c *Client) PostInstallScriptIterator(ctx context.Context, filter *PostInstallScriptsInput) iter.Seq2[PostInstallScript, error] {
	return func(yield func(PostInstallScript, error) bool) {
		pageIndex := 0
		for {
			resp, err := c.PostInstallScripts(ctx, &PaginatedPostInstallScriptsInput{PageIndex: pageIndex, PageSize: 50, Filter: filter})
			if err != nil {
				yield(PostInstallScript{}, err)
				return
			}
			for _, script := range resp.Entries {
				if !yield(script, nil) {
					return
				}
			}
			if resp.IsLastPage {
				return
			}
			pageIndex++
		}
	}
}

func (c *Client) AllServers(ctx context.Context, filter *ServersInput) ([]Server, error) {
	var servers []Server
	for server, err := range c.ServerIterator(ctx, filter) {
		if err != nil {
			return nil, err
		}
		servers = append(servers, server)
	}
	return servers, nil
}

func (c *Client) AllInvoices(ctx context.Context, filter *InvoicesInput) ([]Invoice, error) {
	var invoices []Invoice
	for invoice, err := range c.InvoiceIterator(ctx, filter) {
		if err != nil {
			return nil, err
		}
		invoices = append(invoices, invoice)
	}
	return invoices, nil
}

func (c *Client) AllSubscriptions(ctx context.Context, filter *SubscriptionsInput) ([]Subscription, error) {
	var subs []Subscription
	for sub, err := range c.SubscriptionIterator(ctx, filter) {
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (c *Client) AllPostInstallScripts(ctx context.Context, filter *PostInstallScriptsInput) ([]PostInstallScript, error) {
	var scripts []PostInstallScript
	for script, err := range c.PostInstallScriptIterator(ctx, filter) {
		if err != nil {
			return nil, err
		}
		scripts = append(scripts, script)
	}
	return scripts, nil
}
