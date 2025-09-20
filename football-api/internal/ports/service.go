package ports

type Service interface {
    // Add methods for external services that may be used by the application
    GetClubDetails(clubID string) (ClubDetails, error)
    GetMatchDetails(matchID string) (MatchDetails, error)
    GetStadiumDetails(stadiumID string) (StadiumDetails, error)
}

type ClubDetails struct {
    ID          string
    Name        string
    State       string
    CreationDate string
    IsActive    bool
}

type MatchDetails struct {
    ID         string
    HomeClubID string
    AwayClubID string
    Result     string
    StadiumID  string
    DateTime   string
}

type StadiumDetails struct {
    ID   string
    Name string
}