package handlers

import (
	"fmt"

	"github.com/PJNube/be-extension-template/extension/commands"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/utils/api"
)

type IHandler interface {
	HandleRequest(subject subjectbuilder.Subject, data []byte) *dtos.APIResponse
}

func New(command commands.Command) (IHandler, error) {
	switch command {
	case commands.ExampleCommand:
		return NewExampleHandler(), nil
	default:
		return nil, fmt.Errorf("unknown command: %s", command)
	}
}

func handleRequest(appSubject string, handlers []dtos.RequestHandler) *dtos.APIResponse {
	for _, handler := range handlers {
		rParams, ok := api.ResolveRouteParams(handler.Pattern, appSubject)
		if ok {
			return handler.Handler(rParams)
		}
	}

	return api.BuildNotFoundAPIResponse(fmt.Sprintf("unknown app subject: %s", appSubject))
}
