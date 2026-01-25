package datapacket

import "context"

func (c *Client) SetDefaultTrafficPlan(ctx context.Context, input SetDefaultTrafficPlanInput) (bool, error) {
	const query = `mutation($input: SetDefaultTrafficPlanInput!) { setDefaultTrafficPlan(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetDefaultTrafficPlan bool `json:"setDefaultTrafficPlan"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.SetDefaultTrafficPlan, nil
}

func (c *Client) ConfigureServerLinks(ctx context.Context, input ConfigureServerLinksInput) (*ServerLinksConfigurationTask, error) {
	const query = `mutation($input: ConfigureServerLinksInput!) { configureServerLinks(input: $input) { taskId status } }`
	vars := map[string]any{"input": input}
	var resp struct {
		ConfigureServerLinks ServerLinksConfigurationTask `json:"configureServerLinks"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.ConfigureServerLinks, nil
}

func (c *Client) CreatePostInstallScript(ctx context.Context, input CreatePostInstallScriptInput) (*PostInstallScript, error) {
	const query = `mutation($input: CreatePostInstallScriptInput!) {
		createPostInstallScript(input: $input) { id name createdAt updatedAt content isAutoSelected }
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		CreatePostInstallScript PostInstallScript `json:"createPostInstallScript"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.CreatePostInstallScript, nil
}

func (c *Client) UpdatePostInstallScript(ctx context.Context, input UpdatePostInstallScriptInput) (*PostInstallScript, error) {
	const query = `mutation($input: UpdatePostInstallScriptInput!) {
		updatePostInstallScript(input: $input) { id name createdAt updatedAt content isAutoSelected }
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		UpdatePostInstallScript PostInstallScript `json:"updatePostInstallScript"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.UpdatePostInstallScript, nil
}

func (c *Client) DeletePostInstallScript(ctx context.Context, input DeletePostInstallScriptInput) (bool, error) {
	const query = `mutation($input: DeletePostInstallScriptInput!) { deletePostInstallScript(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		DeletePostInstallScript bool `json:"deletePostInstallScript"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.DeletePostInstallScript, nil
}

func (c *Client) ProvisionServer(ctx context.Context, input ProvisionServerInput) (*Server, error) {
	query := `mutation($input: ProvisionServerInput!) { provisionServer(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		ProvisionServer ProvisionServerResponse `json:"provisionServer"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.ProvisionServer.Server, nil
}

func (c *Client) SetReverseDnsRecord(ctx context.Context, input SetReverseDnsRecordInput) (*IpAddress, error) {
	const query = `mutation($input: SetReverseDnsRecordInput!) {
		setReverseDnsRecord(input: $input) { ip { isPrimary isBgpPrefix type netMask gateway network broadcast ip cidr } }
	}`
	vars := map[string]any{"input": input}
	var resp struct {
		SetReverseDnsRecord SetReverseDnsRecordResponse `json:"setReverseDnsRecord"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.SetReverseDnsRecord.IP, nil
}

func (c *Client) ChangeServerIpmiPassword(ctx context.Context, input ChangeIpmiPasswordInput) (*Server, error) {
	query := `mutation($input: ChangeIpmiPasswordInput!) { changeServerIpmiPassword(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		ChangeServerIpmiPassword ChangeServerIpmiPasswordResponse `json:"changeServerIpmiPassword"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.ChangeServerIpmiPassword.Server, nil
}

func (c *Client) PerformServerPowerAction(ctx context.Context, input PerformServerPowerActionInput) (*Server, error) {
	query := `mutation($input: PerformServerPowerActionInput!) { performServerPowerAction(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		PerformServerPowerAction PerformServerPowerActionResponse `json:"performServerPowerAction"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.PerformServerPowerAction.Server, nil
}

func (c *Client) SetServerAlias(ctx context.Context, input SetServerAliasInput) (*Server, error) {
	query := `mutation($input: SetServerAliasInput!) { setServerAlias(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetServerAlias SetServerAliasResponse `json:"setServerAlias"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.SetServerAlias.Server, nil
}

func (c *Client) SetServerBootDevice(ctx context.Context, input SetServerBootDeviceInput) (*Server, error) {
	query := `mutation($input: SetServerBootDeviceInput!) { setServerBootDevice(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetServerBootDevice SetServerBootDeviceResponse `json:"setServerBootDevice"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.SetServerBootDevice.Server, nil
}

func (c *Client) SetServerPrimaryIp(ctx context.Context, input SetServerPrimaryIpInput) (*Server, error) {
	query := `mutation($input: SetServerPrimaryIpInput!) { setServerPrimaryIp(input: $input) { server { ` + serverFields + ` } } }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetServerPrimaryIp SetServerPrimaryIpResponse `json:"setServerPrimaryIp"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.SetServerPrimaryIp.Server, nil
}

func (c *Client) SetServerTags(ctx context.Context, input SetServerTagsInput) (bool, error) {
	const query = `mutation($input: SetServerTagsInput!) { setServerTags(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetServerTags bool `json:"setServerTags"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.SetServerTags, nil
}

func (c *Client) SetServerTag(ctx context.Context, input SetServerTagInput) (bool, error) {
	const query = `mutation($input: SetServerTagInput!) { setServerTag(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		SetServerTag bool `json:"setServerTag"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.SetServerTag, nil
}

func (c *Client) CreateSupportRequest(ctx context.Context, input CreateSupportRequestInput) (bool, error) {
	const query = `mutation($input: CreateSupportRequestInput!) { createSupportRequest(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		CreateSupportRequest bool `json:"createSupportRequest"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.CreateSupportRequest, nil
}

func (c *Client) SupportRequestReply(ctx context.Context, input SupportRequestReplyInput) (bool, error) {
	const query = `mutation($input: SupportRequestReplyInput!) { supportRequestReply(input: $input) }`
	vars := map[string]any{"input": input}
	var resp struct {
		SupportRequestReply bool `json:"supportRequestReply"`
	}
	if err := c.do(ctx, query, vars, &resp); err != nil {
		return false, err
	}
	return resp.SupportRequestReply, nil
}
