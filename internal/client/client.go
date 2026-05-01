package client

import (
	"context"
	"google.golang.org/grpc"
	"log"
	notespb "notes_utility/proto"
	"time"
)

type Client struct {
	conn *grpc.ClientConn
	api  notespb.NotesServiceClient
}

func New(addr string) *Client {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}

	return &Client{
		conn: conn,
		api:  notespb.NewNotesServiceClient(conn),
	}
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) Add(title string, tag string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := c.api.Add(ctx, &notespb.AddRequest{
		Title: title,
		Tag:   tag,
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println("added id:", res.Id)
}

func (c *Client) List(tag string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := c.api.List(ctx, &notespb.ListRequest{Tag: tag})
	if err != nil {
		log.Fatal(err)
	}

	for _, n := range res.Notes {
		log.Printf("%d %s [%s]\n", n.Id, n.Title, n.Tag)
	}
}