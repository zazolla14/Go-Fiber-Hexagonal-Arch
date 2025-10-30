package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_BulkCreateProduct(t *testing.T) {
	initTest(t)

	for _, tc := range bulkCreateProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			coreMock.EXPECT().BulkCreateProduct(gomock.Any(), tc.Request).Return(tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
			if tc.CoreError != nil {
				goto end
			}

		end:
			appDummy.BulkCreateProduct(ctx, tc.Request)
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
		coreMock.EXPECT().BulkCreateProduct(gomock.Any(), tc.Request).Return(tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
		if tc.CoreError != nil {
			goto end
		}

	end:
		appDummy.BulkCreateProduct(ctx, tc.Request)
	})
}
