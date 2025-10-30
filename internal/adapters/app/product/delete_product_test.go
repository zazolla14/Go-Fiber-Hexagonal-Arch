package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_DeleteProduct(t *testing.T) {
	initTest(t)

	for _, tc := range deleteProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			coreMock.EXPECT().DeleteProduct(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
			if tc.CoreError != nil {
				goto end
			}

		end:
			appDummy.DeleteProduct(ctx, tc.Request)
		})
	}
}

func Fuzz_DeleteProduct(f *testing.F) {
	var tc deleteProductTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		coreMock.EXPECT().DeleteProduct(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
		if tc.CoreError != nil {
			goto end
		}

	end:
		appDummy.DeleteProduct(ctx, tc.Request)
	})
}
