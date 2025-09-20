package http

import (
    "github.com/gorilla/mux"
    "net/http"
    "football-api/internal/adapters/transport/http/handler"
)

func NewRouter(clubHandler *handler.ClubHandler, matchHandler *handler.MatchHandler, stadiumHandler *handler.StadiumHandler) *mux.Router {
    router := mux.NewRouter()

    // Club routes
    router.HandleFunc("/clubs", clubHandler.CreateClub).Methods(http.MethodPost)
    router.HandleFunc("/clubs/{id}", clubHandler.GetClub).Methods(http.MethodGet)
    router.HandleFunc("/clubs/{id}", clubHandler.UpdateClub).Methods(http.MethodPut)
    router.HandleFunc("/clubs/{id}", clubHandler.DeleteClub).Methods(http.MethodDelete)
    router.HandleFunc("/clubs", clubHandler.GetAllClubs).Methods(http.MethodGet)

    // Match routes
    router.HandleFunc("/matches", matchHandler.CreateMatch).Methods(http.MethodPost)
    router.HandleFunc("/matches/{id}", matchHandler.GetMatch).Methods(http.MethodGet)
    router.HandleFunc("/matches/{id}", matchHandler.UpdateMatch).Methods(http.MethodPut)
    router.HandleFunc("/matches/{id}", matchHandler.DeleteMatch).Methods(http.MethodDelete)
    router.HandleFunc("/matches", matchHandler.GetAllMatches).Methods(http.MethodGet)

    // Stadium routes
    router.HandleFunc("/stadiums", stadiumHandler.CreateStadium).Methods(http.MethodPost)
    router.HandleFunc("/stadiums/{id}", stadiumHandler.GetStadium).Methods(http.MethodGet)
    router.HandleFunc("/stadiums/{id}", stadiumHandler.UpdateStadium).Methods(http.MethodPut)
    router.HandleFunc("/stadiums/{id}", stadiumHandler.DeleteStadium).Methods(http.MethodDelete)
    router.HandleFunc("/stadiums", stadiumHandler.GetAllStadiums).Methods(http.MethodGet)

    return router
}