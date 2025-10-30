package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
)

func Test_EditProduct(t *testing.T) {
	initTest(t)

	for _, tc := range editProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			dbMock.EXPECT().UpdateProduct(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
			if tc.DatabaseError != nil {
				goto end
			}

			cacheMock.EXPECT().SetProduct(gomock.Any(), tc.DatabaseResponse).Return(tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))

		end:
			coreDummy.EditProduct(ctx, tc.Request)
		})
	}
}

func Fuzz_EditProduct(f *testing.F) {
	var tc editProductTestCasesPayload
	tcJson, _ := json.Marshal(tc)

	// Use f.Add to provide a seed corpus
	f.Add(tcJson)
	f.Fuzz(func(t *testing.T, data []byte) {
		initTest(t)

		json.Unmarshal(data, &tc)

		var errsSummary errorReceiver
		dbMock.EXPECT().UpdateProduct(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
		if tc.DatabaseError != nil {
			goto end
		}

		cacheMock.EXPECT().SetProduct(gomock.Any(), tc.DatabaseResponse).Return(tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))
	end:
		coreDummy.EditProduct(ctx, tc.Request)
	})
}
