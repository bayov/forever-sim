package core

// Item ID ranges in Forever's client. Forever's own items start at ForeverFirstItemID
// (Skullthumper), the first item above Classic Era's highest (246062 in 1.15.9) that no
// Classic client has. From SodFirstItemID up to there are Season of Discovery's, which the
// Forever client still carries but Forever doesn't use. Python's twin is in
// tools/sources/wago.py.
const (
	SodFirstItemID     = 200000
	ForeverFirstItemID = 246164
)
