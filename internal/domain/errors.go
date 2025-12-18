package domain

import "errors"

var (
	ErrNoRoute       = errors.New("маршрут не найден")
	ErrExternalAPI   = errors.New("ошибка взаимодействия с внешним API")
	ErrInvalidRegion = errors.New("регион не найден")
)
