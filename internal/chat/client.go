package chat

type Client struct {
	send chan []byte
}

func NewClient() *Client {
	return &Client{send: make(chan []byte, 16)}
}

func (c *Client) Messages() <-chan []byte {
	return c.send
}
