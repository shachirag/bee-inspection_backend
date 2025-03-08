package homeHandlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"

	"bee_inspection/dto/user/home"

	"github.com/gofiber/fiber/v2"
)

const whisperAPIURL = "https://api.openai.com/v1/audio/transcriptions"

// @Summary AudioToText
// @Tags home
// @Description AudioToText
// @Accept json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param file formData file true "file"
// @Produce json
// @Success 200 {object} home.AddInspectionResDto
// @Router /user/home/audio-to-text [post]
func AudiozxcToText(c *fiber.Ctx) error {

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AudioToTextResDto{
			Status:  false,
			Message: "Failed to get multipart form: " + err.Error(),
		})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(home.AudioToTextResDto{
			Status:  false,
			Message: "No audio file uploaded",
		})
	}

	audioFile := files[0]
	file, err := audioFile.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AudioToTextResDto{
			Status:  false,
			Message: "Failed to open audio file: " + err.Error(),
		})
	}
	defer file.Close()

	text, err := convertAudioToText(file, audioFile.Filename)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(home.AudioToTextResDto{
			Status:  false,
			Message: "Failed to convert audio to text: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(home.AudioToTextResDto{
		Status:  true,
		Message: "Audio successfully converted to text",
		Text:    text,
	})
}

func convertAudioToText(audioFile io.Reader, filename string) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(part, audioFile)
	if err != nil {
		return "", err
	}

	_ = writer.WriteField("model", "whisper-1")
	_ = writer.WriteField("language", "en") 
	writer.Close()

	req, err := http.NewRequest("POST", whisperAPIURL, body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("OPENAI_KEY"))
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)

		fmt.Println("API Response:", string(bodyBytes))
		return "", fmt.Errorf("OpenAI API error: %s", string(bodyBytes))
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if text, ok := result["text"].(string); ok {
		return text, nil
	}
	return "", fmt.Errorf("failed to get transcription")
}
