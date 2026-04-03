package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go-stock/backend/data"
	"go-stock/backend/db"
	"go-stock/backend/logger"
)

//go:embed static
var staticFS embed.FS

type app struct{}

func main() {
	checkDir("data")
	checkDir("logs")

	if db.Dao == nil {
		db.Init("")
	}

	a := &app{}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", a.health)
	mux.HandleFunc("/api/market/news", a.marketNews)
	mux.HandleFunc("/api/market/sina-news", a.sinaNews)
	mux.HandleFunc("/api/market/foreign-news", a.foreignNews)
	mux.HandleFunc("/api/market/global-indexes", a.globalIndexes)
	mux.HandleFunc("/api/market/industry-rank", a.industryRank)
	mux.HandleFunc("/api/market/money-rank", a.moneyRank)
	mux.HandleFunc("/api/market/long-tiger", a.longTiger)
	mux.HandleFunc("/api/market/hot-stocks", a.hotStocks)
	mux.HandleFunc("/api/market/hot-topics", a.hotTopics)
	mux.HandleFunc("/api/market/calendar", a.marketCalendar)
	mux.HandleFunc("/api/market/invest-calendar", a.investCalendar)
	mux.HandleFunc("/api/market/research-report", a.researchReport)
	mux.HandleFunc("/api/market/industry-research", a.industryResearch)
	mux.HandleFunc("/api/market/notice", a.stockNotice)
	mux.HandleFunc("/api/market/stock-kline", a.stockKLine)
	mux.HandleFunc("/api/market/stock-quote", a.stockQuote)
	mux.HandleFunc("/api/market/industry-money-rank", a.industryMoneyRank)
	mux.HandleFunc("/api/market/money-trend", a.moneyTrend)
	mux.HandleFunc("/api/market/search-stock", a.searchStock)

	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		logger.SugaredLogger.Fatalf("load static files failed: %v", err)
	}
	staticServer := http.FileServer(http.FS(subFS))
	mux.Handle("/", staticServer)

	addr := getAddr()
	logger.SugaredLogger.Infof("market-api started at: %s", addr)
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		logger.SugaredLogger.Fatalf("server failed: %v", err)
	}
}

func (a *app) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"time": time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (a *app) marketNews(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	if source == "" {
		source = "财联社电报"
	}
	limit := 50
	news := data.NewMarketNewsApi().GetNewsList(source, limit)
	writeJSON(w, http.StatusOK, news)
}

func (a *app) sinaNews(w http.ResponseWriter, r *http.Request) {
	news := data.NewMarketNewsApi().GetSinaNews(30)
	writeJSON(w, http.StatusOK, news)
}

func (a *app) foreignNews(w http.ResponseWriter, r *http.Request) {
	news := data.NewMarketNewsApi().TradingViewNews()
	writeJSON(w, http.StatusOK, news)
}

func (a *app) globalIndexes(w http.ResponseWriter, r *http.Request) {
	indexes := data.NewMarketNewsApi().GlobalStockIndexes(10)
	writeJSON(w, http.StatusOK, indexes)
}

func (a *app) industryRank(w http.ResponseWriter, r *http.Request) {
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "0"
	}
	cnt := 150
	if c := r.URL.Query().Get("cnt"); c != "" {
		if parsed, err := strconv.Atoi(c); err == nil {
			cnt = parsed
		}
	}
	rank := data.NewMarketNewsApi().GetIndustryRank(sort, cnt)
	writeJSON(w, http.StatusOK, rank)
}

func (a *app) moneyRank(w http.ResponseWriter, r *http.Request) {
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "netamount"
	}
	rank := data.NewMarketNewsApi().GetMoneyRankSina(sort)
	writeJSON(w, http.StatusOK, rank)
}

func (a *app) longTiger(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	lhb := data.NewMarketNewsApi().LongTiger(date)
	writeJSON(w, http.StatusOK, lhb)
}

func (a *app) hotStocks(w http.ResponseWriter, r *http.Request) {
	marketType := r.URL.Query().Get("market")
	if marketType == "" {
		marketType = "12"
	}
	size := 50
	if s := r.URL.Query().Get("size"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			size = parsed
		}
	}
	stocks := data.NewMarketNewsApi().XUEQIUHotStock(size, marketType)
	writeJSON(w, http.StatusOK, stocks)
}

func (a *app) hotTopics(w http.ResponseWriter, r *http.Request) {
	size := 20
	if s := r.URL.Query().Get("size"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			size = parsed
		}
	}
	topics := data.NewMarketNewsApi().HotTopic(size)
	writeJSON(w, http.StatusOK, topics)
}

func (a *app) marketCalendar(w http.ResponseWriter, r *http.Request) {
	calendar := data.NewMarketNewsApi().ClsCalendar()
	writeJSON(w, http.StatusOK, calendar)
}

func (a *app) investCalendar(w http.ResponseWriter, r *http.Request) {
	yearMonth := r.URL.Query().Get("month")
	if yearMonth == "" {
		yearMonth = time.Now().Format("2006-01")
	}
	calendar := data.NewMarketNewsApi().InvestCalendar(yearMonth)
	writeJSON(w, http.StatusOK, calendar)
}

func (a *app) researchReport(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	days := 30
	if d := r.URL.Query().Get("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			days = parsed
		}
	}
	reports := data.NewMarketNewsApi().StockResearchReport(code, days)
	writeJSON(w, http.StatusOK, reports)
}

func (a *app) industryResearch(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		code = ""
	}
	days := 365
	if d := r.URL.Query().Get("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			days = parsed
		}
	}
	reports := data.NewMarketNewsApi().IndustryResearchReport(code, days)
	writeJSON(w, http.StatusOK, reports)
}

func (a *app) stockNotice(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	notices := data.NewMarketNewsApi().StockNotice(code)
	writeJSON(w, http.StatusOK, notices)
}

func (a *app) stockKLine(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	days := 365
	if d := r.URL.Query().Get("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			days = parsed
		}
	}
	klt := r.URL.Query().Get("klt")
	if klt == "" {
		klt = "240"
	}
	kline := data.NewStockDataApi().GetKLineData(code, klt, int64(days))
	writeJSON(w, http.StatusOK, kline)
}

func (a *app) stockQuote(w http.ResponseWriter, r *http.Request) {
	symbol := r.URL.Query().Get("symbol")
	if symbol == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "symbol is required"})
		return
	}
	stockInfos, err := data.NewStockDataApi().GetStockCodeRealTimeData(symbol)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, stockInfos)
}

func (a *app) industryMoneyRank(w http.ResponseWriter, r *http.Request) {
	fenlei := r.URL.Query().Get("fenlei")
	if fenlei == "" {
		fenlei = "0"
	}
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "netamount"
	}
	rank := data.NewMarketNewsApi().GetIndustryMoneyRankSina(fenlei, sort)
	writeJSON(w, http.StatusOK, rank)
}

func (a *app) moneyTrend(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "code is required"})
		return
	}
	days := 30
	if d := r.URL.Query().Get("days"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			days = parsed
		}
	}
	trend := data.NewMarketNewsApi().GetStockMoneyTrendByDay(code, days)
	writeJSON(w, http.StatusOK, trend)
}

func (a *app) searchStock(w http.ResponseWriter, r *http.Request) {
	question := r.URL.Query().Get("question")
	if question == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question is required"})
		return
	}
	result := data.NewSearchStockApi(question).SearchStock()
	writeJSON(w, http.StatusOK, result)
}

func getAddr() string {
	addr := strings.TrimSpace(os.Getenv("MARKET_API_ADDR"))
	if addr == "" {
		addr = ":18888"
	}
	return addr
}

func checkDir(dir string) {
	_, err := os.Stat(dir)
	if os.IsNotExist(err) {
		_ = os.Mkdir(dir, os.ModePerm)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
