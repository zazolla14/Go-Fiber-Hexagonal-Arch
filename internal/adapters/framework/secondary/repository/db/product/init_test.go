package db

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	timenowDummy        time.Time
	errorDummy          error
	objectIdDummy       primitive.ObjectID
	ctx                 context.Context
	dbNameDummy         string
	collectionNameDummy string
)

func initTest() {
	timenowDummy = time.Now()
	errorDummy = errors.New("error dummy")
	objectIdDummy = primitive.NewObjectID()
	ctx = context.Background()
	dbNameDummy = "dummy"
	collectionNameDummy = "dummy"
}

// type errorReceiver struct {
// 	err error
// }

// func (s *errorReceiver) errorTimes(err error) int {
// 	result := 0
// 	if s.err == nil {
// 		result = 1
// 	}

// 	if err != nil {
// 		s.err = err
// 	}

// 	return result
// }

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
