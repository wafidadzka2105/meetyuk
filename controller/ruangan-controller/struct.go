package ruangancontroller

import (
	"ruangrapatbe/controller"
	"ruangrapatbe/repository"
)

type RuanganHandler struct {
	ruangan repository.RuanganRepository
}

func NewRuanganController(ruangan repository.RuanganRepository) controller.RuanganController{
	return &RuanganHandler{
		ruangan: ruangan,
	}
}

