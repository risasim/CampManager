package services

import (
	"context"
	"errors"
	"server/api/database"
	"server/api/model"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/api/idtoken"
)

type AuthService struct {
	store     *database.Store
	jwtSecret []byte
}

func NewAuthService(store *database.Store, secret string) *AuthService {
	return &AuthService{
		store:     store,
		jwtSecret: []byte(secret),
	}
}

// UserClaims defines the structure of our JWT payload
type UserClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// AuthenticateGoogle handles the mobile ID Token, verifies it, and returns a custom JWT
func (s *AuthService) AuthenticateGoogle(ctx context.Context, idToken string) (string, error) {
	// 1. Verify the token with Google's servers
	payload, err := idtoken.Validate(ctx, idToken, s.googleID)
	if err != nil {
		return "", errors.New("invalid google token")
	}

	sub := payload.Subject
	email := payload.Claims["email"].(string)

	// 2. Find or Create the User in MongoDB
	var user model.User
	err = s.collection.FindOne(ctx, bson.M{"sub": sub}).Decode(&user)

	if err == mongo.ErrNoDocuments {
		user = model.User{
			ID:      primitive.NewObjectID(),
			Sub:     sub,
			Email:   email,
			MyCamps: []primitive.ObjectID{},
		}
		_, err := s.collection.InsertOne(ctx, user)
		if err != nil {
			return "", err
		}
	}

	// 3. Generate our internal JWT for the mobile app
	return s.generateJWT(user)
}

func (s *AuthService) generateJWT(user model.User) (string, error) {
	claims := UserClaims{
		UserID: user.ID.Hex(),
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)), // 3 days
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
