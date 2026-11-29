package user

import (
	"fmt"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repository *Repository
	Jwt        *[]byte
}

func NewService(repository *Repository, jwt *[]byte) *Service {
	return &Service{Repository: repository, Jwt: jwt}
}

func (s *Service) Create(request *RegisterRequest, tokenDst *string) error {
	entity := &User{
		Name:  request.Name,
		Email: request.Email,
	}
	if err := s.Repository.FindByEmail(entity); err == nil {
		return ErrEmailTaken
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	entity.Password = string(hashed)
	err = s.Repository.Create(entity)

	if err != nil {
		return err
	}

	token, err := CreateToken(strconv.Itoa(entity.ID), *s.Jwt)
	if err != nil {
		return ErrTokenFailed
	}
	*tokenDst = token
	return err
}

func (s *Service) Login(request *LoginRequest, tokenDst *string) error {
	entity := &User{
		Email: request.Email,
	}
	if err := s.Repository.FindByEmail(entity); err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(entity.Password), []byte(request.Password)); err != nil {
		return ErrWrongPassword
	}
	token, err := CreateToken(strconv.Itoa(entity.ID), *s.Jwt)
	if err != nil {
		return fmt.Errorf("Failed create token %w", err)
	}
	*tokenDst = token
	return err
}
