package auth

// Service combines a UserStore and a TokenService into the high-level auth
// operations the transport layer needs (Signup, Login, Verify).
type Service struct {
	store  UserStore
	tokens *TokenService
}

// NewService wires a store and token service together.
func NewService(store UserStore, tokens *TokenService) *Service {
	return &Service{store: store, tokens: tokens}
}

// Signup creates a new account.
func (s *Service) Signup(username, password string) error {
	return s.store.Create(username, password)
}

// Login verifies credentials and returns a signed token on success.
func (s *Service) Login(username, password string) (string, error) {
	if err := s.store.Verify(username, password); err != nil {
		return "", err
	}
	return s.tokens.Issue(username)
}

// Verify validates a token and returns the username.
func (s *Service) Verify(token string) (string, error) {
	return s.tokens.Verify(token)
}

// Close releases the underlying store.
func (s *Service) Close() error {
	return s.store.Close()
}
