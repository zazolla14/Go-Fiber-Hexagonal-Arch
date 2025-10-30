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
			cacheMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.RedisResponse, tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))
			if tc.RedisResponse.Id != "" {
				goto end
			}

			dbMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
			if tc.DatabaseError != nil {
				goto end
			}

		end:
			coreDummy.GetProductById(ctx, tc.Request)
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
		cacheMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.RedisResponse, tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))
		if tc.RedisResponse.Id != "" {
			goto end
		}

		dbMock.EXPECT().GetProductById(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
		if tc.DatabaseError != nil {
			goto end
		}

	end:
		coreDummy.GetProductById(ctx, tc.Request)
	})
}
