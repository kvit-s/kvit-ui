package phone

// PayloadOf is what the phone's service worker is sent for a notification,
// for tests outside the package.
func PayloadOf(s *Server, n Notification) []byte { return s.payloadOf(n) }

// PairHint is the pairing page's own line under the code.
var PairHint = pairHint
