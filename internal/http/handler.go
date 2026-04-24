package apphttp

import (
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/config"
	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/packcalc"
	"github.com/aleksandarbrajkovic/order-pack-calculator/web"
)

type Server struct {
	store      *config.PackStore
	calculator *packcalc.Calculator
	templates  *template.Template
	static     http.Handler
}

type indexViewData struct {
	PackSizesCSV string
}

type packSizesResponse struct {
	PackSizes []int `json:"pack_sizes"`
}

type updatePackSizesRequest struct {
	PackSizes []int `json:"pack_sizes"`
}

type calculateRequest struct {
	Amount int `json:"amount"`
}

type calculateResponse struct {
	PackSizes []int             `json:"pack_sizes"`
	Result    packcalc.Solution `json:"result"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewServer(store *config.PackStore) (*Server, error) {
	templates, err := template.ParseFS(web.Assets, "templates/*.html")
	if err != nil {
		return nil, err
	}

	staticFiles, err := fs.Sub(web.Assets, "static")
	if err != nil {
		return nil, err
	}

	return &Server{
		store:      store,
		calculator: packcalc.NewCalculator(),
		templates:  templates,
		static:     http.FileServer(http.FS(staticFiles)),
	}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", s.static))
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/pack-sizes", s.handlePackSizes)
	mux.HandleFunc("/api/calculate", s.handleCalculate)
	return mux
}

func (s *Server) handleIndex(responseWriter http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/" {
		http.NotFound(responseWriter, request)
		return
	}

	if request.Method != http.MethodGet {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	data := indexViewData{
		PackSizesCSV: joinPackSizes(s.store.Get()),
	}

	if err := s.templates.ExecuteTemplate(responseWriter, "index.html", data); err != nil {
		http.Error(responseWriter, "failed to render page", http.StatusInternalServerError)
	}
}

func (s *Server) handleHealth(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	writeJSON(responseWriter, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePackSizes(responseWriter http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(responseWriter, http.StatusOK, packSizesResponse{PackSizes: s.store.Get()})
	case http.MethodPut:
		var payload updatePackSizesRequest
		if err := decodeJSON(request, &payload); err != nil {
			writeJSON(responseWriter, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		if err := s.store.Set(payload.PackSizes); err != nil {
			writeJSON(responseWriter, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}

		writeJSON(responseWriter, http.StatusOK, packSizesResponse{PackSizes: s.store.Get()})
	default:
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
	}
}

func (s *Server) handleCalculate(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writeJSON(responseWriter, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var payload calculateRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeJSON(responseWriter, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	packSizes := s.store.Get()
	result, err := s.calculator.Calculate(payload.Amount, packSizes)
	if err != nil {
		statusCode := http.StatusBadRequest
		if !errors.Is(err, packcalc.ErrInvalidAmount) {
			statusCode = http.StatusInternalServerError
		}
		writeJSON(responseWriter, statusCode, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(responseWriter, http.StatusOK, calculateResponse{
		PackSizes: packSizes,
		Result:    result,
	})
}

func decodeJSON(request *http.Request, destination any) error {
	if request.Body == nil {
		return errors.New("request body is required")
	}

	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func writeJSON(responseWriter http.ResponseWriter, statusCode int, payload any) {
	responseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	responseWriter.WriteHeader(statusCode)

	if err := json.NewEncoder(responseWriter).Encode(payload); err != nil {
		http.Error(responseWriter, err.Error(), http.StatusInternalServerError)
	}
}

func joinPackSizes(packSizes []int) string {
	parts := make([]string, 0, len(packSizes))
	for _, size := range packSizes {
		parts = append(parts, strconv.Itoa(size))
	}
	return strings.Join(parts, ", ")
}
