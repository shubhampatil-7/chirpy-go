package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/shubhampatil-7/chirpy-go.git/internal/auth"
	"github.com/shubhampatil-7/chirpy-go.git/internal/database"
)

func (apicfg *apiConfig) handlerUsersCreate(w http.ResponseWriter, r *http.Request) {
	type paramters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type returnVals struct {
		ID          uuid.UUID `json:"id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}
	decoder := json.NewDecoder(r.Body)
	params := paramters{}
	err := decoder.Decode(&params)

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}

	// hash the password
	hashed_password, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password", err)
		return
	}

	user, err := apicfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashed_password})

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Create User", err)
	}
	returnValues := returnVals{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, 201, returnValues)

}

func (apicfg *apiConfig) handlerUserLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password         string `json:"password"`
		Email            string `json:"email"`
		ExpiresInSeconds *int   `json:"expires_in_seconds"`
	}

	type returnVals struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid parameters entered", err)
		return
	}

	// check email
	userDetails, err := apicfg.dbQueries.FindUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldnt Find User with that email", err)
		return
	}
	// check if password is correct
	isMatch, err := auth.CheckPasswordHash(params.Password, userDetails.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something Went wrong", err)
		return
	}

	if !isMatch {
		respondWithJSON(w, http.StatusUnauthorized, "Incorrect password")
		return
	}

	token, err := auth.MakeJWT(userDetails.ID, apicfg.JWTSECRET, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create Token", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	_, err = apicfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    userDetails.ID,
		ExpiresAt: time.Now().UTC().Add(60 * 24 * time.Hour),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't store refresh token", err)
		return
	}

	returnValues := returnVals{
		ID:           userDetails.ID,
		CreatedAt:    userDetails.CreatedAt,
		UpdatedAt:    userDetails.UpdatedAt,
		Email:        userDetails.Email,
		Token:        token,
		RefreshToken: refreshToken,
		IsChirpyRed:  userDetails.IsChirpyRed,
	}
	respondWithJSON(w, 200, returnValues)
}

func (apicfg *apiConfig) handlerUserRefresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No token provided", err)
		return
	}

	user, err := apicfg.dbQueries.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "Invalid or expired refresh token", nil)
		} else {
			respondWithError(w, http.StatusInternalServerError, "Something went wrong", err)
		}
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, apicfg.JWTSECRET, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, struct {
		Token string `json:"token"`
	}{Token: accessToken})
}

func (apicfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No token provided", err)
		return
	}

	err = apicfg.dbQueries.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't revoke token", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (apicfg *apiConfig) handlerUserUpdate(w http.ResponseWriter, r *http.Request) {
	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid parameters entered", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	fmt.Printf("TOKEN: %v", token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not a valid Token", err)
		return
	}

	userId, err := auth.ValidateJWT(token, apicfg.JWTSECRET)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Not a valid User", err)
		return
	}

	row, err := apicfg.dbQueries.FindUserByID(r.Context(), userId)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't Find this user", err)
		return
	}

	hashed_pass, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Hash Password for this user", err)
		return
	}

	updatedUser, err := apicfg.dbQueries.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:          params.Email,
		HashedPassword: hashed_pass,
		ID:             row.ID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
		return
	}

	returnValues := returnVals{
		ID:        updatedUser.ID,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
		Email:     updatedUser.Email,
	}
	respondWithJSON(w, 200, returnValues)
}

func (apicfg *apiConfig) handlerUpgradeUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Not a valid Request", err)
		return
	}

	if params.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, "")
		return
	}
	id, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldnt Parse USER ID", err)
		return
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Only with apikey allowed", err)
		return
	}

	if apiKey != apicfg.POLKAKEY {
		respondWithError(w, http.StatusUnauthorized, "Not a valid apikey", err)
		return
	}

	_, err = apicfg.dbQueries.FindUserByID(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couln't find this user id", err)
		return
	}
	err = apicfg.dbQueries.UpdateToRed(r.Context(), id)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couln't upgrage this user id to red", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, "")

}
