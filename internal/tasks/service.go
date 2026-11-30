package tasks

type Service struct {
	Repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{Repository: repository}
}

func (s *Service) Create(request *Request) error {
	entity := Task{
		Task_name:   request.Task_name,
		Task_detail: request.Task_detail,
	}
	err := s.Repository.Create(&entity)
	return err
}

// how do i get the current user id aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
func (s *Service) List(uId *int) ([]Response, error) {
	var entities []Task
	err := s.Repository.List(&entities, uId)
	return ToResponses(entities), err
}
