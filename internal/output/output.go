package output

import (
	"encoding/json"
	"io"
)

func WriteJSON(w io.Writer, value any) error {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}

	_, err = w.Write(append(body, '\n'))
	return err
}
