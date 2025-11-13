package handlers

import (
	"github.com/PJNube/be-extension-template/models"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/rparams"
	"github.com/PJNube/lib-models/utils/api"
)

type ExampleHandler struct {
	// INJECT YOUR DEPENDENCIES HERE LIKE Database, thirdparty clients, etc.
	// Database yourpackage.Database
	// ThirdPartyClient yourpackage.ThirdPartyClient
}

func (e *ExampleHandler) HandleRequest(subject subjectbuilder.Subject, data []byte) *dtos.APIResponse {
	// Add nats subject and its corresponding handler in this section
	switch subject.AppSubject {
	case "get.api.example.models":
		return e.listExampleModels(data)
	default:
		handlers := []dtos.RequestHandler{
			{
				Pattern: "get.api.example.models.id.:id",
				Handler: func(rParams rparams.Params) *dtos.APIResponse {
					return e.getExampleModel(rParams, data)
				},
			},
		}
		return handleRequest(subject.AppSubject, handlers)
	}
}

func (e *ExampleHandler) listExampleModels(_ []byte) *dtos.APIResponse {
	results := []*models.Example{
		{
			ID:          "1",
			Name:        "Example 1",
			Description: "This is the first example",
		},
	}

	return api.BuildGetAPIResponse(results, nil)
}

func (e *ExampleHandler) getExampleModel(rparams rparams.Params, _ []byte) *dtos.APIResponse {
	id := rparams.Get("id")
	result := &models.Example{
		ID:          id,
		Name:        "Example " + id,
		Description: "This is example number " + id,
	}

	return api.BuildGetAPIResponse(result, nil)
}

func NewExampleHandler() IHandler {
	return &ExampleHandler{
		// Initialize your dependencies here
	}
}
