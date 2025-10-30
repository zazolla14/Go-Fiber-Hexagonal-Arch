package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_GetProductById(t *testing.T) {
	initTest(t)

	for _, tc := range getProductByIdTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			coreMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
			if tc.CoreError != nil {
				goto end
			}

		end:
			appDummy.GetProductById(ctx, tc.Request)
		})
	}
}

func Fuzz_GetProductById(f *testing.F) {
	var tc getProductByIdTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		coreMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
		if tc.CoreError != nil {
			goto end
		}

	end:
		appDummy.GetProductById(ctx, tc.Request)
	})
}
