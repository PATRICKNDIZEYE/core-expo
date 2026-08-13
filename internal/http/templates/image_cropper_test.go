package templates

import (
	"os"
	"strings"
	"testing"
)

func TestImagePickerUsesProfessionalVectorActions(t *testing.T) {
	t.Parallel()
	sourceBytes, err := os.ReadFile("../../../web/static/js/image-cropper.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(sourceBytes)
	for _, required := range []string{"image-crop-picker", "image-crop-action-icon", "Choose photo", "Take photo"} {
		if !strings.Contains(source, required) {
			t.Errorf("image picker is missing %q", required)
		}
	}
	if strings.Contains(source, "📷") {
		t.Error("image picker still uses the camera emoji")
	}
}
