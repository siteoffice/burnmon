package uistyle

import (
	"encoding/json"

	"burnmon/internal/statewords"
)

// StateWordsMarker is where a page gets the word table. Inject replaces it with a script line
// that defines BM_STATE_WORDS, so both apps read the same words (rule 15, one word per meaning).
const StateWordsMarker = "/*BM_STATEWORDS*/"

// StateWords maps a state name the code keeps (the snapshot field names do not change) to the
// word a person reads on screen. Gate 3 of 2026-12-06: "blocked" reads "needs you", the red state.
var StateWords = statewords.Words

func stateWordsScript() string {
	b, _ := json.Marshal(StateWords)
	return "var BM_STATE_WORDS=" + string(b) + ";"
}
