package nats_test

import (
	"context"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	natsgo "github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"

	nats "yadro.com/course/update/adapters/nats"
)

func runTestNATS(t *testing.T) *server.Server {
	t.Helper()

	opts := &server.Options{
		Port: -1,
	}

	ns, err := server.NewServer(opts)
	require.NoError(t, err)

	go ns.Start()

	// ждём готовности сервера
	if !ns.ReadyForConnections(5 * time.Second) {
		t.Fatal("NATS server not ready")
	}

	t.Cleanup(func() {
		ns.Shutdown()
	})

	return ns
}

func connectNATS(t *testing.T, ns *server.Server) *natsgo.Conn {
	t.Helper()

	nc, err := natsgo.Connect(ns.ClientURL())
	require.NoError(t, err)

	t.Cleanup(func() {
		nc.Close()
	})

	return nc
}

func TestNATSPublisher_PublishDBUpdated(t *testing.T) {
	ns := runTestNATS(t)
	nc := connectNATS(t, ns)

	publisher := nats.NewPublisher(nc)

	sub, err := nc.SubscribeSync("xkcd.db.updated")
	require.NoError(t, err)

	err = publisher.PublishDBUpdated(context.Background())
	require.NoError(t, err)

	msg, err := sub.NextMsg(time.Second)
	require.NoError(t, err)

	require.Equal(t, "updated", string(msg.Data))
}
