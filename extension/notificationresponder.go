package extension

import (
	"github.com/PJNube/be-extension-template/constants"
	"github.com/PJNube/be-extension-template/extension/handlers"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/PJNube/lib-nats/utils/notification"
	"github.com/nats-io/nats.go"
)

func (e *Extension) notificationNatsHandler(msg *nats.Msg) {
	handler := handlers.NotificationHandler{}
	_ = handler.HandleRequest(&subjectbuilder.Subject{AppSubject: msg.Subject}, nil, msg.Data)
}

func (e *Extension) addNotificationResponders(subject, connectionUUID string) error {
	if e.Client == nil {
		return nil
	}
	_, err := e.Client.Subscribe(connectionUUID, subject, e.notificationNatsHandler)
	return err
}

func (e *Extension) SetupNotificationResponders() error {
	topic := notification.BuildSubject(constants.Profile, constants.Vendor)
	err := e.addNotificationResponders(topic, constants.NatsConnectionUUID)
	if err != nil {
		return err
	}

	return nil
}
