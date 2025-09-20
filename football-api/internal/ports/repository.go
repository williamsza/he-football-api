package ports

type Repository interface {
    // Club methods
    CreateClub(club Club) error
    GetClubByID(id string) (Club, error)
    UpdateClub(club Club) error
    DeleteClub(id string) error
    ListClubs() ([]Club, error)

    // Match methods
    CreateMatch(match Match) error
    GetMatchByID(id string) (Match, error)
    UpdateMatch(match Match) error
    DeleteMatch(id string) error
    ListMatches() ([]Match, error)

    // Stadium methods
    CreateStadium(stadium Stadium) error
    GetStadiumByID(id string) (Stadium, error)
    UpdateStadium(stadium Stadium) error
    DeleteStadium(id string) error
    ListStadiums() ([]Stadium, error)
}