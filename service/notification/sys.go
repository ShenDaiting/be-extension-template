package service

import (
	"fmt"

	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/enums/notification"
	"github.com/PJNube/lib-nats/pjnnats"
)

type SystemNotification struct {
	client *pjnnats.Client
}

func (d *SystemNotification) HandlerNotification(payload *dtos.NotificationPayload) *dtos.APIResponse {
	switch payload.Event {
	case string(notification.Install):
		// Add your on `install` logic here
		fmt.Println("System Extensions Install Notification : ", payload.Data.(map[string]interface{}))
		return nil
	case string(notification.Uninstall):
		// Add your on `uninstall` logic here
		fmt.Println("System Extensions Uninstall Notification : ", payload.Data.(map[string]interface{}))
		return nil
	default:
		fmt.Println("UNKNOWN notification event")
	}

	return nil
}

func NewSystemNotification(client *pjnnats.Client) Notify {
	return &SystemNotification{client: client}
}
