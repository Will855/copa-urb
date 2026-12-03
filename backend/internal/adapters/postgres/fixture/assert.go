package fixture

import uc "github.com/copaurb/futsalpro/backend/internal/usecase/fixture"

// El repositorio implementa el puerto que define el caso de uso.
var _ uc.Repository = (*Repo)(nil)
