package handlers

import (
	"errors"
	"fmt"
	"strings"

	service "github.com/PJNube/be-extension-template/service/notification"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/utils/api"
	"github.com/PJNube/lib-nats/pjnnats"
)

type NotificationHandler struct {
	client *pjnnats.Client
}

func (h *NotificationHandler) HandleRequest(subject *subjectbuilder.Subject, qParams []byte, body any) *dtos.APIResponse {
	payload, ok := body.(*dtos.NotificationPayload)
	if !ok {
		return api.BuildAPIParseError(errors.New("invalid payload body for notification handler"))
	}

	parts := strings.Split(subject.AppSubject, ".")
	notifier, ok := service.NotificationService[parts[len(parts)-1]]
	if !ok {
		return api.BuildAPIParseError(fmt.Errorf("notifier not found for the subject %s", subject.AppSubject))
	}

	return notifier(h.client).HandlerNotification(payload)
}
