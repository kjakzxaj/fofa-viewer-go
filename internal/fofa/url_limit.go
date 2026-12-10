package fofa

// MaxSafeGETLen is a conservative total URL length for FOFA search/next (GET).
const MaxSafeGETLen = 6000

// GETLength returns the encoded GET URL length for a FOFA query (no next token).
func (c *Client) GETLength(query string, full bool) int {
	return len(c.SearchURL(query, full, ""))
}