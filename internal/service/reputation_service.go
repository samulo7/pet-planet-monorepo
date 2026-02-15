package service

import (
	"fmt"
	"pet-planet/internal/model"
	"pet-planet/internal/repository"
	"time"
)

type ReputationService struct {
	userRepo       *repository.UserRepository
	videoRepo      *repository.VideoRepository
	imageRepo      *repository.ImageRepository
	experienceRepo *repository.ExperienceRepository
	reviewRepo     *repository.CatfoodReviewRepository
}

func NewReputationService(
	userRepo *repository.UserRepository,
	videoRepo *repository.VideoRepository,
	imageRepo *repository.ImageRepository,
	experienceRepo *repository.ExperienceRepository,
	reviewRepo *repository.CatfoodReviewRepository,
) *ReputationService {
	return &ReputationService{
		userRepo:       userRepo,
		videoRepo:      videoRepo,
		imageRepo:      imageRepo,
		experienceRepo: experienceRepo,
		reviewRepo:     reviewRepo,
	}
}

func (s *ReputationService) CalculateUserReputation(userID int64) (int, error) {
	user, err := s.userRepo.FindByID(uint64(userID))
	if err != nil {
		return 0, err
	}

	score := 10

	daysSinceRegister := int(time.Since(user.CreatedAt).Hours() / 24)
	registerScore := daysSinceRegister / 30
	if registerScore > 20 {
		registerScore = 20
	}
	score += registerScore

	contentCount := user.VideoCount + user.ExperienceCount
	contentScore := contentCount / 2
	if contentScore > 20 {
		contentScore = 20
	}
	score += contentScore

	followerScore := user.FollowerCount / 10
	if followerScore > 15 {
		followerScore = 15
	}
	score += followerScore

	totalLikes, err := s.getTotalLikes(userID)
	if err != nil {
		return 0, err
	}
	likeScore := totalLikes / 50
	if likeScore > 15 {
		likeScore = 15
	}
	score += likeScore

	verifiedScore := user.VerifiedOrderCount * 2
	if verifiedScore > 20 {
		verifiedScore = 20
	}
	score += verifiedScore

	if score > 100 {
		score = 100
	}

	return score, nil
}

func (s *ReputationService) getTotalLikes(userID int64) (int, error) {
	videoLikes, err := s.videoRepo.SumLikeCountByUserID(uint64(userID))
	if err != nil {
		return 0, fmt.Errorf("sum video likes failed: %w", err)
	}

	imageLikes, err := s.imageRepo.SumLikeCountByUserID(uint64(userID))
	if err != nil {
		return 0, fmt.Errorf("sum image likes failed: %w", err)
	}

	experienceLikes, err := s.experienceRepo.SumLikeCountByUserID(uint64(userID))
	if err != nil {
		return 0, fmt.Errorf("sum experience likes failed: %w", err)
	}

	totalLikes := videoLikes + imageLikes + experienceLikes
	return int(totalLikes), nil
}

func (s *ReputationService) UpdateUserReputation(userID int64) error {
	score, err := s.CalculateUserReputation(userID)
	if err != nil {
		return err
	}

	return s.userRepo.UpdateReputation(userID, score)
}

func (s *ReputationService) CalculateReviewTrustScore(review *model.CatfoodReview, userReputation int) int {
	score := 10

	if review.HasVerifiedOrder && review.OrderImageURL != nil && *review.OrderImageURL != "" {
		score += 50
	}

	reputationScore := int(float64(userReputation) * 0.3)
	score += reputationScore

	if review.HasImages {
		score += 3
	}
	if review.HasVideo {
		score += 5
	}
	if len(review.Content) > 50 {
		score += 2
	}

	if score > 100 {
		score = 100
	}

	return score
}
