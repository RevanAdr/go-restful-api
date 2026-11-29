package user

type Service struct {
	Repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{Repository: repository}
}

func (s *Service) Create(request *RegisterRequest) error {
	entity := User{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
	}

	err := s.Repository.Create(&entity)
	return err
}
