package pdf

import (
	"checker/model"
	"fmt"
	"log"

	"github.com/signintech/gopdf"
)

type Generator struct {
}

func NewGenerator() *Generator {
	return &Generator{}
}
func (g *Generator) GenerateReport(results map[int][]model.URLResult) ([]byte, error) {
	log.Printf("Starting PDF generation for %d result sets", len(results))
	
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

	g.generateReportBody(&pdf, results)

	pdfBytes := pdf.GetBytesPdf()
	if pdfBytes == nil {
		log.Println("Error: failed to generate PDF bytes")
		return nil, fmt.Errorf("failed to generate PDF bytes")
	}
	log.Printf("PDF generated successfully with size: %d bytes", len(pdfBytes))
	return pdfBytes, nil
}
func (g *Generator) generateReportBody(pdf *gopdf.GoPdf, results map[int][]model.URLResult) {
	log.Println("Generating PDF report body")
	pdf.AddPage()

	err := pdf.AddTTFFont("dejavu", "./font/DejaVuSans.ttf")
	if err != nil {
		log.Printf("Error adding font: %v", err)
		return
	}

	err = pdf.SetFont("dejavu", "", 12)
	if err != nil {
		log.Printf("Error setting font: %v", err)
		return
	}

	totalURLs := 0
	for _, urls := range results {
		totalURLs += len(urls)
	}

	log.Printf("Total URLs to include in report: %d", totalURLs)
	pdf.SetX(50)
	pdf.Cell(nil, "Report")
	pdf.Br(20)
	pdf.SetX(50)
	pdf.Cell(nil, "Total URLs Checked: ")
	pdf.Cell(nil, fmt.Sprintf("%d", totalURLs))
	pdf.Br(20)
	pdf.SetX(50)
	pdf.Cell(nil, "All URLs:")
	pdf.Br(20)
	
	for id, urls := range results {
		log.Printf("Processing results for ID: %d, found %d URLs", id, len(urls))
		pdf.SetX(50)
		pdf.Cell(nil, fmt.Sprintf("Results for ID: %d", id))
		pdf.Br(15)
		for _, url := range urls {
			pdf.SetX(50)
			pdf.Cell(nil, "URL: "+url.URL)
			pdf.Br(10)
			pdf.SetX(50)
			pdf.Cell(nil, fmt.Sprintf("Status: %s (Code: %d)", url.Status, url.Code))
			pdf.Br(10)
			if url.Error != "" {
				pdf.SetX(50)
				pdf.Cell(nil, "Error: "+url.Error)
				pdf.Br(15)
			} else {
				pdf.Br(5)
			}
		}
		pdf.Br(10)
	}
	log.Println("PDF report body generation completed")
}
