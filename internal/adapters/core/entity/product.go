package entity

import (
	"gitlab.edot.id/edot/R_n_D/boilerplate-gofiber-hexarch/proto"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
	StatusDeleted  Status = "deleted"
)

func (s Status) String() string {
	return string(s)
}

type SortDirection string

const (
	SortDirectionASC  SortDirection = "ASC"
	SortDirectionDESC SortDirection = "DESC"
)

func (s SortDirection) String() string {
	return string(s)
}

type Product struct {
	Id        string
	Code      string
	Name      string
	Status    Status
	CreatedAt int64
	CreatedBy int64
	UpdatedAt int64
	UpdatedBy int64
	DeletedAt int64
	DeletedBy int64
}

type ProductFilter struct {
	Keyword       string
	Status        Status
	SortField     string
	SortDirection SortDirection
	Page          int64
	Limit         int64
}

func (p Product) ToProto() *proto.Product {
	return &proto.Product{
		Id:        p.Id,
		Code:      p.Code,
		Name:      p.Name,
		Status:    p.Status.String(),
		CreatedAt: p.CreatedAt,
		CreatedBy: p.CreatedBy,
		UpdatedAt: p.UpdatedAt,
		UpdatedBy: p.UpdatedBy,
		DeletedAt: p.DeletedAt,
		DeletedBy: p.DeletedBy,
	}
}

func ProductProtoToDomain(p *proto.Product) Product {
	if p != nil {
		return Product{
			Id:        p.Id,
			Code:      p.Code,
			Name:      p.Name,
			Status:    Status(p.Status),
			CreatedAt: p.CreatedAt,
			CreatedBy: p.CreatedBy,
			UpdatedAt: p.UpdatedAt,
			UpdatedBy: p.UpdatedBy,
			DeletedAt: p.DeletedAt,
			DeletedBy: p.DeletedBy,
		}
	}
	return Product{}
}
