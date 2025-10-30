package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
	emxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-event-manager-go/config"
	mqxConfig "gitlab.edot.id/edot/core-api/sdk/sdk-mq-go/config"
)

func Test_BulkCreateProduct(t *testing.T) {
	initTest(t)

	for _, tc := range bulkCreateProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			body, _ := json.Marshal(tc.Request)
			if tc.MarshalError != nil {
				goto end
			}

			eventMock.EXPECT().CreateEvent(gomock.Any(), entity.Event{
				Exchange:      string(mqxConfig.ExchangeTest),
				RoutingKey:    string(mqxConfig.RoutingTest),
				Message:       string(body),
				Source:        "boilerplate",
				MQClusterName: mqxConfig.Esuite.String(),
				DBClusterName: emxConfig.EsuiteDBCluster,
			}).Return(tc.EventError).Times(errsSummary.errorTimes(tc.EventError))
			if tc.EventError != nil {
				goto end
			}

		end:
			coreDummy.BulkCreateProduct(ctx, tc.Request)
		})
	}
}

func Fuzz_BulkCreateProduct(f *testing.F) {
	var tc bulkCreateProductTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		body, _ := json.Marshal(tc.Request)
		if tc.MarshalError != nil {
			goto end
		}

		eventMock.EXPECT().CreateEvent(gomock.Any(), entity.Event{
			Exchange:      string(mqxConfig.ExchangeTest),
			RoutingKey:    string(mqxConfig.RoutingTest),
			Message:       string(body),
			Source:        "boilerplate",
			MQClusterName: mqxConfig.Esuite.String(),
			DBClusterName: emxConfig.EsuiteDBCluster,
		}).Return(tc.EventError).Times(errsSummary.errorTimes(tc.EventError))
		if tc.EventError != nil {
			goto end
		}

	end:
		coreDummy.BulkCreateProduct(ctx, tc.Request)
	})
}
