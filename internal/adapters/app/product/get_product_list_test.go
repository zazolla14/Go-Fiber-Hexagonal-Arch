package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_GetProductList(t *testing.T) {
	initTest(t)

	for _, tc := range getProductListTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			dbMock.EXPECT().GetProductList(gomock.Any(), tc.Request).Return(tc.DatabaseProductResponse, tc.DatabasePaginationResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
			if tc.DatabaseError != nil {
				goto end
			}

		end:
			appDummy.GetProductList(ctx, tc.Request)
		})
	}
}

func Fuzz_GetProductList(f *testing.F) {
	var tc getProductListTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		dbMock.EXPECT().GetProductList(gomock.Any(), tc.Request).Return(tc.DatabaseProductResponse, tc.DatabasePaginationResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
		if tc.DatabaseError != nil {
			goto end
		}

	end:
		appDummy.GetProductList(ctx, tc.Request)
	})
}
