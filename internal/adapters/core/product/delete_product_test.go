package product

import (
	"encoding/json"
	"testing"

	"github.com/golang/mock/gomock"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/adapters/core/entity"
)

func Test_DeleteProduct(t *testing.T) {
	initTest(t)

	for _, tc := range deleteProductTestCases() {
		t.Run(tc.TestingName, func(t *testing.T) {
			var errsSummary errorReceiver
			tc.Request.Status = entity.StatusDeleted
			tc.Request.DeletedAt = timenowDummy.Unix()
			dbMock.EXPECT().DeleteProduct(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
			if tc.DatabaseError != nil {
				goto end
			}

			cacheMock.EXPECT().DeleteProduct(gomock.Any(), tc.DatabaseResponse).Return(tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))

		end:
			coreDummy.DeleteProduct(ctx, tc.Request)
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
		tc.Request.Status = entity.StatusDeleted
		tc.Request.DeletedAt = timenowDummy.Unix()
		dbMock.EXPECT().DeleteProduct(gomock.Any(), tc.Request).Return(tc.DatabaseResponse, tc.DatabaseError).Times(errsSummary.errorTimes(tc.DatabaseError))
		if tc.DatabaseError != nil {
			goto end
		}

		cacheMock.EXPECT().DeleteProduct(gomock.Any(), tc.DatabaseResponse).Return(tc.RedisError).Times(errsSummary.errorTimes(tc.RedisError))

	end:
		coreDummy.DeleteProduct(ctx, tc.Request)
	})
}
