package client

import "exercise/exec_03/internal/database"

type Client struct {
	c database.Connection
}

func NewClient() *Client {
	return &Client{
		c: database.NewConnection(),
	}
}

func (client *Client) Query() string {
	return "查询成功"
}
