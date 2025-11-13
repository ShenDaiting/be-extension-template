package extension

import (
	"github.com/PJNube/be-extension-template/extension/commands"
	"github.com/PJNube/be-extension-template/extension/handlers"
	"github.com/PJNube/be-extension-template/utils/subjectbuilder"
	"github.com/PJNube/lib-models/dtos"
	"github.com/PJNube/lib-models/utils/api"
)

func (e *Extension) handler(subject subjectbuilder.Subject, data []byte) *dtos.APIResponse {
	command, err := commands.ParseCommand(subject.GetCommand())
	if err != nil {
		return api.BuildAPIParseError(err)
	}

	handler, err := handlers.New(*command)
	if err != nil {
		return api.BuildAPIParseError(err)
	}
	return handler.HandleRequest(subject, data)
}
