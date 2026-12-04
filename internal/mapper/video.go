package mapper

import (
	"github.com/evrone/go-clean-template/internal/controller/restapi/v1/request"
	"github.com/evrone/go-clean-template/internal/controller/restapi/v1/response"
	"github.com/evrone/go-clean-template/internal/entity"
)

// ToVideoEntity converts CreateVideoUpload request DTO to Video Entity
func ToVideoEntity(userID string, req request.CreateVideoUpload, id, s3Key string) entity.Video {
	visibility := entity.VideoVisibilityPublic
	if req.Visibility != "" {
		visibility = entity.VideoVisibility(req.Visibility)
	}

	return entity.Video{
		ID:           id,
		UserID:       userID,
		Title:        req.Title,
		Description:  req.Description,
		Category:     req.Category,
		Status:       entity.VideoStatusPending,
		Visibility:   visibility,
		RawS3Key:     s3Key,
		ThumbnailUrl: req.ThumbnailURL,
		Duration:     req.Duration,
		IsReel:       req.IsReel,
	}
}

// ApplyVideoUpdate applies UpdateVideo DTO fields onto an existing Video Entity
func ApplyVideoUpdate(v *entity.Video, req request.UpdateVideo) {
	if req.Title != "" {
		v.Title = req.Title
	}
	if req.Description != nil {
		v.Description = *req.Description
	}
	if req.Category != "" {
		v.Category = req.Category
	}
	if req.Visibility != "" {
		v.Visibility = entity.VideoVisibility(req.Visibility)
	}
	if req.ThumbnailURL != nil {
		v.SetThumbnail(*req.ThumbnailURL)
	}
}

// ApplyThumbnailUpdate applies UpdateThumbnail DTO field onto Video Entity
func ApplyThumbnailUpdate(v *entity.Video, req request.UpdateThumbnail) {
	if req.ThumbnailURL != "" {
		v.SetThumbnail(req.ThumbnailURL)
	}
}

// ToVideoResponse converts Video Entity to VideoResponse DTO
func ToVideoResponse(v entity.Video) response.VideoResponse {
	return response.VideoResponse{
		DurationSeconds: v.DurationSeconds,
		PositionSeconds: v.PositionSeconds,
		Completed:       v.Completed,
		ReplaySessionID: v.ReplaySessionID,
		ReplayStartedAt: v.ReplayStartedAt,
		ID:              v.ID,
		Creator: response.VideoCreator{
			ID:     v.UserID,
			Name:   v.UserName,
			Avatar: v.UserAvatar,
		},
		Title:        v.Title,
		Description:  v.Description,
		Category:     v.Category,
		Status:       string(v.Status),
		Visibility:   string(v.Visibility),
		HLSUrl:       entity.SignHLSLink(v.HLSUrl),
		ThumbnailUrl: v.PlaybackThumbnail(),
		Duration:     v.Duration,
		IsReel:       v.IsReel,
		Views:        v.Views,
		CreatedAt:    v.CreatedAt,
		UpdatedAt:    v.UpdatedAt,
	}
}

// ToVideoResponses converts Video Entity slice to VideoResponse DTO slice
func ToVideoResponses(videos []entity.Video) []response.VideoResponse {
	res := make([]response.VideoResponse, len(videos))
	for i, v := range videos {
		res[i] = ToVideoResponse(v)
	}
	return res
}

// ToVideoPageResponse wraps Video Entity slice into standardized PageResponse DTO
func ToVideoPageResponse(videos []entity.Video, totalItems, page, limit int) response.PageResponse[response.VideoResponse] {
	totalPages := 0
	if limit > 0 {
		totalPages = (totalItems + limit - 1) / limit
	}

	return response.PageResponse[response.VideoResponse]{
		Success: true,
		Data:    ToVideoResponses(videos),
		Pagination: response.PaginationMeta{
			TotalItems:  totalItems,
			TotalPages:  totalPages,
			CurrentPage: page,
			Limit:       limit,
		},
	}
}
