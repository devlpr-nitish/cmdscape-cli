package api

import "context"

func (c *Client) Login(ctx context.Context, identifier, password, deviceName, shellType string) (*LoginData, error) {
	req := loginRequest{
		Identifier: identifier,
		Password:   password,
		DeviceName: deviceName,
		ShellType:  shellType,
	}

	var data LoginData
	if err := c.do(ctx, "POST", "/api/v1/auth/login", "", req, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (c *Client) Logout(ctx context.Context, token string) error {
	return c.do(ctx, "POST", "/api/v1/auth/logout", token, nil, nil)
}
