package update

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"yadro.com/course/api/core"
	updatepb "yadro.com/course/proto/update"
)

type Client struct {
	log    *slog.Logger
	client updatepb.UpdateClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		client: updatepb.NewUpdateClient(conn),
		log:    log,
	}, nil
}

func NewClientFromConn(conn *grpc.ClientConn, log *slog.Logger) *Client {
	return &Client{
		log:    log,
		client: updatepb.NewUpdateClient(conn),
	}
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	if err != nil {
		c.log.Error("update service ping failed", "error", err)
	}
	return err
}

func (c Client) Status(ctx context.Context) (core.UpdateStatus, error) {
	updateStatus, err := c.client.Status(ctx, &emptypb.Empty{})
	if err != nil {
		return core.StatusUpdateUnknown, errors.New("error during getting status")
	}
	c.log.Debug("updateStatus", "value", updateStatus)
	switch updateStatus.Status {
	case updatepb.Status_STATUS_IDLE:
		return core.StatusUpdateIdle, nil
	case updatepb.Status_STATUS_RUNNING:
		return core.StatusUpdateRunning, nil
	default:
		return core.StatusUpdateUnknown, errors.New("unknown status")
	}

}

func (c Client) Stats(ctx context.Context) (core.UpdateStats, error) {
	stats, err := c.client.Stats(ctx, &emptypb.Empty{})
	if err != nil {
		c.log.Error("update service Stats failed", "error", err)
		return core.UpdateStats{}, err
	}

	return core.UpdateStats{
		WordsTotal:    int(stats.WordsTotal),
		WordsUnique:   int(stats.WordsUnique),
		ComicsFetched: int(stats.ComicsFetched),
		ComicsTotal:   int(stats.ComicsTotal),
	}, nil

}

func (c Client) Update(ctx context.Context) error {
	_, err := c.client.Update(ctx, &emptypb.Empty{})
	if err != nil {
		c.log.Error("update service Update failed", "error", err)

		st, ok := status.FromError(err)
		if ok && st.Code() == codes.FailedPrecondition {
			return core.ErrUpdateAccepted
		}

		return err
	}

	return nil
}
func (c Client) Drop(ctx context.Context) error {
	_, err := c.client.Drop(ctx, &emptypb.Empty{})
	if err != nil {
		c.log.Error("update service Drop failed", "error", err)
		return err
	}

	return err
}
