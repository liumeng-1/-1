package service

type StallService interface {
}

type stallService struct {
}

func NewStallService() StallService {
	return &stallService{}
}
