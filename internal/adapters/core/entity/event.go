package entity

import (
	emxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/config"
)

type Event struct {
	Exchange      string
	RoutingKey    string
	Message       string
	Source        string
	MQClusterName string
	DBClusterName emxConfig.DBCluster
}
