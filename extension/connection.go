package extension

import (
	"errors"
	"os"

	"github.com/PJNube/be-extension-template/constants"
	"github.com/PJNube/lib-nats/pjnnats"
	"github.com/nats-io/nats.go"
)

func (e *Extension) AddLocalNats() error {
	if e.Client == nil {
		return errors.New("no nats client available")
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}

	_, err := e.Client.AddConnection(&pjnnats.NewOpts{
		URL:             natsURL,
		EnableJetStream: true,
	}, constants.NatsConnectionUUID)

	return err

}
