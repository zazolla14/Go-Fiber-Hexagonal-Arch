package product

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/core"
	cm "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/cache/mock"
	dbm "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/db/mock"
	em "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/event/mock"
	gm "gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/internal/ports/secondary/grpc/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	timenowDummy  time.Time
	errorDummy    error
	objectIdDummy primitive.ObjectID
	ctx           context.Context

	dbMock            *dbm.MockProductDBInterface
	cacheMock         *cm.MockProductCacheInterface
	eventMock         *em.MockEventInterface
	productClientMock *gm.MockProductGrpcInterface

	coreDummy core.ProductInterface
)

func initTest(t *testing.T) {
	timenowDummy = time.Now()
	errorDummy = errors.New("error dummy")
	objectIdDummy = primitive.NewObjectID()
	ctx = context.Background()

	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()

	dbMock = dbm.NewMockProductDBInterface(mockCtrl)
	cacheMock = cm.NewMockProductCacheInterface(mockCtrl)
	eventMock = em.NewMockEventInterface(mockCtrl)
	productClientMock = gm.NewMockProductGrpcInterface(mockCtrl)

	coreDummy = NewProduct(Config{
		DB:            dbMock,
		Cache:         cacheMock,
		Event:         eventMock,
		ProductClient: productClientMock,
	})
}

type errorReceiver struct {
	err error
}

func (s *errorReceiver) errorTimes(err error) int {
	result := 0
	if s.err == nil {
		result = 1
	}

	if err != nil {
		s.err = err
	}

	return result
}

func Err(t *testing.T, err error) {
	if (err != nil) != true {
		t.Fatalf("error expected to be error not : %+v", err)
		return
	}
}

func NoErr(t *testing.T, err error) {
	if (err != nil) != false {
		t.Fatalf("error expected to be nil, not : %+v", err)
		return
	}
}

func NotNil(t *testing.T, data interface{}) {
	if reflect.DeepEqual(data, nil) {
		t.Fatalf("data expected to be not nil, but got nil")
		return
	}
}

func Nil(t *testing.T, data interface{}) {
	if !reflect.DeepEqual(data, nil) {
		t.Fatalf("data expected to be nil, but got not nil")
		return
	}
}

func Equal(t *testing.T, a interface{}, e interface{}) {
	if !reflect.DeepEqual(a, e) {
		t.Fatalf("[actual]:%v is expected to be equal to [expected]:%v", a, e)
		return
	}
}

func NotEqual(t *testing.T, a interface{}, e interface{}) {
	if reflect.DeepEqual(a, e) {
		t.Fatalf("[actual]:%v is expected to be not equal to [expected]:%v", a, e)
		return
	}
}
