package main

import (
	"os"
	"os/signal"
	"path"
	"syscall"

	"github.com/PJNube/be-extension-template/config"
	"github.com/PJNube/be-extension-template/constants"
	"github.com/PJNube/be-extension-template/extension"
	"github.com/PJNube/be-extension-template/logger"
	"github.com/PJNube/lib-extensions/builder"
	"github.com/PJNube/lib-extensions/pjnextensions"
	"github.com/PJNube/lib-nats/utils/notification"
	"github.com/rs/zerolog/log"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "build" {
		err := builder.PackageExtension()
		if err != nil {
			panic(err)
		}
		return
	}
	pjnextensions.Setup(constants.ExtensionID)
	if err := pjnextensions.GetRootCmd().Execute(); err != nil {
		log.Fatal().Msg(err.Error())
		return
	}

	pjExt := pjnextensions.GetExtension()
	conf := config.InitConfig(path.Join(pjExt.RootDir, pjExt.ExtensionDir, "config", "config.yaml"))

	logger.ConfigureLogger(conf.LogLevel)

	ext := extension.New(constants.ExtensionID)
	err := ext.AddLocalNats()
	if err != nil {
		log.Fatal().Msg(err.Error())
		return
	}

	notificationSubject := notification.BuildSubject(constants.Profile, constants.Vendor, constants.ExtensionID)
	_ = ext.Client.PublishNotification(
		constants.NatsConnectionUUID, notificationSubject,
		"start",
		"myextension started",
	)

	err = ext.SetupNatsResponder()
	if err != nil {
		log.Fatal().Msg(err.Error())
		return
	}

	err = ext.SetupNotificationResponders()
	if err != nil {
		log.Fatal().Msg(err.Error())
		return
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	_ = ext.Client.PublishNotification(
		constants.NatsConnectionUUID, notificationSubject,
		"stop",
		"myextension stopped",
	)
	ext.Client.Close()
}
