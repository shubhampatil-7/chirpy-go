package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/shubhampatil-7/chirpy-go.git/internal/auth"
	"github.com/shubhampatil-7/chirpy-go.git/internal/database"
)

func (apiCfg *apiConfig) handlerChripCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserId    uuid.UUID `json:"user_id"`
		Token     string    `json:"token"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Input Format", err)
		return
	}

	isValidChirp, chirp, err := handlerChirpValidation(params.Body)

	if !isValidChirp || err != nil {
		respondWithError(w, http.StatusBadRequest, "Not a valid chirp", err)
		return
	}

	// get toekn
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Token Found", err)
		return
	}
	// validateToken

	userid, err := auth.ValidateJWT(token, apiCfg.JWTSECRET)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Token Found", err)
		return
	}

	createdChirp, err := apiCfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   chirp,
		UserID: userid,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create chirp", err)
		return
	}

	respondWithJSON(w, 201, returnVals{
		ID:        createdChirp.ID,
		CreatedAt: createdChirp.CreatedAt,
		UpdatedAt: createdChirp.UpdatedAt,
		Body:      createdChirp.Body,
		UserId:    createdChirp.UserID,
	})
}
func (apiCfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserId    uuid.UUID `json:"user_id"`
	}
	chirps := []returnVals{}

	query := r.URL.Query().Get("author_id")

	sortParam := r.URL.Query().Get("sort")
	if sortParam == "" {
		sortParam = "asc"
	}

	if query == "" {
		// Get all chirps
		data, err := apiCfg.dbQueries.GetAllChirps(r.Context())
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't retrieve chirps", err)
			return
		}
		for _, chirp := range data {
			chirps = append(chirps, returnVals{
				ID:        chirp.ID,
				CreatedAt: chirp.CreatedAt,
				UpdatedAt: chirp.UpdatedAt,
				Body:      chirp.Body,
				UserId:    chirp.UserID,
			})
		}
	} else {
		// Get chirps by author_id
		userID, err := uuid.Parse(query)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Couldn't parse author_id", err)
			return
		}

		data, err := apiCfg.dbQueries.GetChirpsByAuthorID(r.Context(), userID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Couldn't retrieve chirps", err)
			return
		}

		for _, chirp := range data {
			chirps = append(chirps, returnVals{
				ID:        chirp.ID,
				CreatedAt: chirp.CreatedAt,
				UpdatedAt: chirp.UpdatedAt,
				Body:      chirp.Body,
				UserId:    chirp.UserID,
			})
		}
	}

	// Sort AFTER both branches
	sort.Slice(chirps, func(i, j int) bool {
		if sortParam == "desc" {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		}
		return chirps[i].CreatedAt.Before(chirps[j].CreatedAt)
	})

	respondWithJSON(w, 200, chirps)
}

func (apiCfg *apiConfig) handlerGetChirpByID(w http.ResponseWriter, r *http.Request) {
	type returnVals struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserId    uuid.UUID `json:"user_id"`
	}

	chirpID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "ID NOT VALID", err)
		return
	}
	data, err := apiCfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "ID NOT FOUND", err)
		return
	}

	respondWithJSON(w, 200, data.Body)

}

func (apicfg *apiConfig) handlerChirpDelete(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		ChirpID string `json:"chirpID"`
	}

	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Parse chirp ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't Get token", err)
		return
	}

	userID, err := auth.ValidateJWT(token, apicfg.JWTSECRET)
	if err != nil {
		respondWithError(w, http.StatusForbidden, "You are not Authorized", err)
		return
	}
	chirp, err := apicfg.dbQueries.FindChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't Find this chirp", err)
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "You are not the owner of this chirp", err)
		return
	}

	err = apicfg.dbQueries.DeleteChirpByID(r.Context(), chirpID)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't Delete chirp", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}
