package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_BulkCreateProductConsumer(t *testing.T) {
	initTest(t)

	for _, tc := range bulkCreateProductConsumerTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			dbMock.EXPECT().BulkInsertProduct(gomock.Any(), tc.Request).Return(tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
			if tc.DatabaseError != nil {
				goto end
			}

		end:
			coreDummy.BulkCreateProductConsumer(ctx, tc.Request, tc.EventID)
		})
	}
}

func Fuzz_BulkCreateProductConsumer(f *testing.F) {
	var tc bulkCreateProductConsumerTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		dbMock.EXPECT().BulkInsertProduct(gomock.Any(), tc.Request).Return(tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
		if tc.DatabaseError != nil {
			goto end
		}

	end:
		coreDummy.BulkCreateProductConsumer(ctx, tc.Request, tc.EventID)
	})
}
