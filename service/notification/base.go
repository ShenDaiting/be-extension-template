package service

import (
	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/libconstants"
	"github.com/PJNube/lib-nats/pjnnats"
)

type Notify interface {
	HandlerNotification(payload *dtos.NotificationPayload) *dtos.APIResponse
}

var NotificationService = notificationService()

func notificationService() map[string]func(*pjnnats.Client) Notify {
	return map[string]func(*pjnnats.Client) Notify{
		libconstants.SysKeyword: NewSystemNotification,
	}
}
