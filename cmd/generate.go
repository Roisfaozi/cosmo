package cmd

import (
	"cloud.google.com/go/vertexai/genai"
	"context"
	"encoding/json"
	"fmt"
	"github.com/Roisfaozi/cosmo/pkg"
	"github.com/barasher/go-exiftool"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type MetadataResponse struct {
	Title       string `json:"title"`
	Keywords    string `json:"tags"`
	Description string `json:"description"`
}

var prompt = "Analyze this image and provide detailed metadata for adobe stock:\nimportant, don't use words this, that, these, special characters, :, etc. title A rich keywords title descriptive minimum arround 70 to 200 characters, don\\'t repeat words. Keywords tags 50 keyword words based on subject, object, event, place. Output format: <tag1>, <tag2>, <tag3>,  ..., <tagN> description A detailed 2-3 sentence description with rich keywords\nThe output must be in JSON.\nExample:\n{ \"title\": \"Abstract Blue Flowing Waves Background Design\", \"tags\": \"abstract, background, blue, wave, flow, fluid, curve, smooth, elegant, design, art, modern, dynamic, motion, energy, light, dark, gradient, 3d, render, illustration, backdrop, wallpaper, futuristic, minimal, simple, clean, shape, form, pattern, texture, bright, vibrant, deep, rich, color, style, graphic, digital, creative, imagination, concept, idea, element, detail, composition, visual, aesthetic, artistic, beautiful, attractive, stylish, trendy, contemporary\", \"description\": \"Abstract background with smooth, flowing blue waves. The elegant curves and dynamic motion create a sense of energy and fluidity. Ideal for modern and futuristic designs, this background adds a touch of sophistication and visual appeal.\" }\n\nEnsure all responses are factual and based solely on visible elements in the image."

// GenerateMetadataCommand returns a cobra.Command that generates metadata for images
// using Anthropic's Claude API via Google Vertex AI
func GenerateMetadataCommand() *cobra.Command {
	var (
		outputCSV string
		region    string
		project   string
	)

	project = os.Getenv("GOOGLE_CLOUD_PROJECT")
	region = os.Getenv("GOOGLE_CLOUD_REGION")

	if region == "" {
		region = "us-central1"
	}

	cmd := &cobra.Command{
		Use:   "generate-metadata [directory]",
		Short: "Generate metadata for images using Claude AI",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			dir := args[0]
			if err := GenerateMetadata(dir, outputCSV, region, project); err != nil {
				log.Fatalf("Error generating metadata: %v", err)
			}
		},
	}

	cmd.Flags().StringVar(&outputCSV, "output", "generated_metadata.csv", "Output CSV file path")
	cmd.Flags().StringVar(&region, "region", region, "Google Cloud region")
	cmd.Flags().StringVar(&project, "project", project, "Google Cloud project ID")

	return cmd
}

func GenerateMetadata(dir, outputCSV, region, project string) error {

	modelName := os.Getenv("GOOGLE_CLOUD_VERTEX_MODEL")
	log.Println(modelName)
	if modelName == "" {
		modelName = "gemini-1.5-pro-002"
	}
	ctx := context.Background()

	client, err := genai.NewClient(ctx, project, region)
	if err != nil {
		return fmt.Errorf("unable to create client: %v", err)
	}
	defer client.Close()

	model := client.GenerativeModel(modelName)

	// Get list of image files
	var files []string
	for _, ext := range []string{"jpg", "jpeg", "png"} {
		fs, err := filepath.Glob(filepath.Join(dir, "*."+ext))
		if err != nil {
			return fmt.Errorf("failed to read directory: %w", err)
		}
		files = append(files, fs...)
	}
	log.Println("init files", files)
	// Prepare CSV data
	csvData := [][]string{
		{"SourceFile", "ObjectName", "Caption-Absctract", "Keywords", "CopyrightStatus", "Marked", "CopyrightNotice"},
	}
	e, err := exiftool.NewExiftool()
	if err != nil {
		return fmt.Errorf("failed to initialize ExifTool: %w", err)
	}
	defer e.Close()
	for _, file := range files {
		log.Printf("Processing %s", file)

		ext := strings.ToLower(filepath.Ext(file))

		imgExt := ext[1:]

		imgData, err := encodeImage(file)
		if err != nil {
			log.Printf("Error encoding image %s: %v", file, err)
			continue
		}

		img := genai.ImageData(imgExt, imgData)
		prompt := genai.Text(prompt)

		resp, err := model.GenerateContent(ctx, img, prompt)
		if err != nil {
			log.Printf("Error generating content for %s: %v", file, err)
			continue
		}

		var responseText string
		for _, part := range resp.Candidates[0].Content.Parts {
			if textPart, ok := part.(genai.Text); ok {
				responseText += string(textPart)
			}
		}

		// Coba bersihkan string JSON
		responseText = strings.Trim(responseText, "`")
		cleanedResponse := strings.TrimSpace(responseText)
		cleanedResponse = strings.TrimPrefix(cleanedResponse, "json")

		metadata := &MetadataResponse{}
		err = json.Unmarshal([]byte(cleanedResponse), metadata)
		if err != nil {
			log.Println("cleanedResponse", cleanedResponse)
			log.Printf("Error parsing response for %s: %v", file, err)
			continue
		}

		// Split tags into keywords
		csvRow := []string{
			file,
			metadata.Title,
			metadata.Description,
			metadata.Keywords,
			"protected",
			"TRUE",
			"All Rights Reserved",
		}
		pkg.UpdateMetadata(e, file, metadata.Title, metadata.Description, metadata.Keywords, "protected", "TRUE", "All Rights Reserved")
		log.Println("ini: ", file, metadata.Title)
		csvData = append(csvData, csvRow)
		time.Sleep(1 * time.Minute)
	}

	// Write CSV file
	if err := writeCSVFile(outputCSV, csvData); err != nil {
		return fmt.Errorf("failed to write CSV: %w", err)
	}

	log.Printf("Successfully generated metadata for %d images", len(files))
	return nil
}

func encodeImage(file string) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	imgData, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	return imgData, nil
}

func writeCSVFile(outputCSV string, csvData [][]string) error {
	f, err := os.Create(outputCSV)
	if err != nil {
		return err
	}
	defer f.Close()

	for _, row := range csvData {
		_, err := f.WriteString(strings.Join(row, ",") + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}
