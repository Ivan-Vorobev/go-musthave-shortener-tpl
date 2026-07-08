package service

import (
	"Ivan-Vorobev/go-musthave-shortener-tpl/internal/model"
	"Ivan-Vorobev/go-musthave-shortener-tpl/internal/repository"
)

func NewShortLinkService() *ShortLinkService {
	return &ShortLinkService{
		repo: repository.NewShortLinkRepository(),
	}
}

type ShortLinkService struct {
	repo *repository.ShortLinkRepository
}

func (s *ShortLinkService) Create(link model.Link) (model.ShortLink, error) {
	return s.repo.Create(link)
}

func (s *ShortLinkService) Get(shortLink model.ShortLink) (model.Link, error) {
	return s.repo.Get(shortLink)
}
