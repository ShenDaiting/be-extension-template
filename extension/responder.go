package extension

import (
	"encoding/json"
	"fmt"

	"github.com/PJNube/be-extension-template/constants"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog/log"
)

func (e *Extension) natsHandler(msg *nats.Msg) *nats.Msg {
	parsedSubject, err := subjectbuilder.ParseSubject(msg.Subject)
	if err != nil || parsedSubject == nil {
		return &nats.Msg{}
	}

	result := e.handler(*parsedSubject, msg.Data)
	data, _ := json.Marshal(result)
	return &nats.Msg{Data: data}
}

func (e *Extension) SetupNatsResponder() error {
	subject := fmt.Sprintf("local.%s.>", e.AppID)
	log.Info().Msgf("Setting up NATS responder for subject: %s", subject)
	err := e.addNatsResponders(subject, constants.NatsConnectionUUID)
	if err != nil {
		log.Err(err)
		return err
	}
	return nil
}

func (e *Extension) addNatsResponders(subject, connectionUUID string) error {
	if e.Client == nil {
		log.Warn().Msg("Not nats client available")
		return nil
	}
	return e.Client.SubscribeWithRespond(connectionUUID, subject, e.natsHandler)
}
