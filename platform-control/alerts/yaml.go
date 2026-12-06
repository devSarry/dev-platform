package alerts

import (
	"bytes"

	"gopkg.in/yaml.v3"
)

func yamlDocument(objects ...any) ([]byte, error) {
	output := []byte(generatedHeader)
	for i, object := range objects {
		if i > 0 {
			output = append(output, []byte("---\n")...)
		}

		var buffer bytes.Buffer
		encoder := yaml.NewEncoder(&buffer)
		encoder.SetIndent(2)
		if err := encoder.Encode(object); err != nil {
			return nil, err
		}
		if err := encoder.Close(); err != nil {
			return nil, err
		}
		output = append(output, buffer.Bytes()...)
	}

	return output, nil
}
