package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_CreateProduct(t *testing.T) {
	initTest(t)

	for _, tc := range createProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			coreMock.EXPECT().CreateProduct(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
			if tc.CoreError != nil {
				goto end
			}

		end:
			appDummy.CreateProduct(ctx, tc.Request)
		})
	}
}

func Fuzz_CreateProduct(f *testing.F) {
	var tc createProductTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		coreMock.EXPECT().CreateProduct(gomock.Any(), tc.Request).Return(tc.CoreResponse, tc.CoreError).Times(errsSummary.errorTimes(tc.CoreError))
		if tc.CoreError != nil {
			goto end
		}

	end:
		appDummy.CreateProduct(ctx, tc.Request)
	})
}
