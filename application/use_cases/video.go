package usecases

import "encoder/application/services"

type VideoUseCase = services.VideoService

func NewVideoUseCase() VideoUseCase {
	return services.NewVideoService()
}
