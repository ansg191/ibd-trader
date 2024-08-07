package scrapfly

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ScraperResponse struct {
	Config struct {
		Asp                         bool        `json:"asp"`
		AutoScroll                  bool        `json:"auto_scroll"`
		Body                        interface{} `json:"body"`
		Cache                       bool        `json:"cache"`
		CacheClear                  bool        `json:"cache_clear"`
		CacheTtl                    int         `json:"cache_ttl"`
		CorrelationId               interface{} `json:"correlation_id"`
		CostBudget                  interface{} `json:"cost_budget"`
		Country                     interface{} `json:"country"`
		Debug                       bool        `json:"debug"`
		Dns                         bool        `json:"dns"`
		Env                         string      `json:"env"`
		Extract                     interface{} `json:"extract"`
		ExtractionModel             interface{} `json:"extraction_model"`
		ExtractionModelCustomSchema interface{} `json:"extraction_model_custom_schema"`
		ExtractionPrompt            interface{} `json:"extraction_prompt"`
		ExtractionTemplate          interface{} `json:"extraction_template"`
		Format                      string      `json:"format"`
		Geolocation                 interface{} `json:"geolocation"`
		Headers                     struct {
			Cookie []string `json:"Cookie"`
		} `json:"headers"`
		JobUuid              interface{} `json:"job_uuid"`
		Js                   interface{} `json:"js"`
		JsScenario           interface{} `json:"js_scenario"`
		Lang                 interface{} `json:"lang"`
		LogEvictionDate      string      `json:"log_eviction_date"`
		Method               string      `json:"method"`
		Origin               string      `json:"origin"`
		Os                   interface{} `json:"os"`
		Project              string      `json:"project"`
		ProxyPool            string      `json:"proxy_pool"`
		RenderJs             bool        `json:"render_js"`
		RenderingStage       string      `json:"rendering_stage"`
		RenderingWait        int         `json:"rendering_wait"`
		Retry                bool        `json:"retry"`
		ScheduleName         interface{} `json:"schedule_name"`
		ScreenshotFlags      interface{} `json:"screenshot_flags"`
		ScreenshotResolution interface{} `json:"screenshot_resolution"`
		Screenshots          interface{} `json:"screenshots"`
		Session              interface{} `json:"session"`
		SessionStickyProxy   bool        `json:"session_sticky_proxy"`
		Ssl                  bool        `json:"ssl"`
		Tags                 interface{} `json:"tags"`
		Timeout              int         `json:"timeout"`
		Url                  string      `json:"url"`
		UserUuid             string      `json:"user_uuid"`
		Uuid                 string      `json:"uuid"`
		WaitForSelector      interface{} `json:"wait_for_selector"`
		WebhookName          interface{} `json:"webhook_name"`
	} `json:"config"`
	Context struct {
		Asp                     interface{} `json:"asp"`
		BandwidthConsumed       int         `json:"bandwidth_consumed"`
		BandwidthImagesConsumed int         `json:"bandwidth_images_consumed"`
		Cache                   struct {
			Entry interface{} `json:"entry"`
			State string      `json:"state"`
		} `json:"cache"`
		Cookies []struct {
			Comment  interface{} `json:"comment"`
			Domain   string      `json:"domain"`
			Expires  *string     `json:"expires"`
			HttpOnly bool        `json:"http_only"`
			MaxAge   interface{} `json:"max_age"`
			Name     string      `json:"name"`
			Path     string      `json:"path"`
			Secure   bool        `json:"secure"`
			Size     int         `json:"size"`
			Value    string      `json:"value"`
			Version  interface{} `json:"version"`
		} `json:"cookies"`
		Cost struct {
			Details []struct {
				Amount      int    `json:"amount"`
				Code        string `json:"code"`
				Description string `json:"description"`
			} `json:"details"`
			Total int `json:"total"`
		} `json:"cost"`
		CreatedAt   string      `json:"created_at"`
		Debug       interface{} `json:"debug"`
		Env         string      `json:"env"`
		Fingerprint string      `json:"fingerprint"`
		Headers     struct {
			Cookie string `json:"Cookie"`
		} `json:"headers"`
		IsXmlHttpRequest bool        `json:"is_xml_http_request"`
		Job              interface{} `json:"job"`
		Lang             []string    `json:"lang"`
		Os               struct {
			Distribution string `json:"distribution"`
			Name         string `json:"name"`
			Type         string `json:"type"`
			Version      string `json:"version"`
		} `json:"os"`
		Project string `json:"project"`
		Proxy   struct {
			Country  string `json:"country"`
			Identity string `json:"identity"`
			Network  string `json:"network"`
			Pool     string `json:"pool"`
		} `json:"proxy"`
		Redirects []interface{} `json:"redirects"`
		Retry     int           `json:"retry"`
		Schedule  interface{}   `json:"schedule"`
		Session   interface{}   `json:"session"`
		Spider    interface{}   `json:"spider"`
		Throttler interface{}   `json:"throttler"`
		Uri       struct {
			BaseUrl    string      `json:"base_url"`
			Fragment   interface{} `json:"fragment"`
			Host       string      `json:"host"`
			Params     interface{} `json:"params"`
			Port       int         `json:"port"`
			Query      string      `json:"query"`
			RootDomain string      `json:"root_domain"`
			Scheme     string      `json:"scheme"`
		} `json:"uri"`
		Url     string      `json:"url"`
		Webhook interface{} `json:"webhook"`
	} `json:"context"`
	Insights interface{}   `json:"insights"`
	Result   ScraperResult `json:"result"`
	Uuid     string        `json:"uuid"`
}

type ScraperResult struct {
	BrowserData struct {
		JavascriptEvaluationResult interface{}   `json:"javascript_evaluation_result"`
		JsScenario                 []interface{} `json:"js_scenario"`
		LocalStorageData           struct {
		} `json:"local_storage_data"`
		SessionStorageData struct {
		} `json:"session_storage_data"`
		Websockets []interface{} `json:"websockets"`
		XhrCall    interface{}   `json:"xhr_call"`
	} `json:"browser_data"`
	Content         string            `json:"content"`
	ContentEncoding string            `json:"content_encoding"`
	ContentFormat   string            `json:"content_format"`
	ContentType     string            `json:"content_type"`
	Cookies         []ScraperCookie   `json:"cookies"`
	Data            interface{}       `json:"data"`
	Dns             interface{}       `json:"dns"`
	Duration        float64           `json:"duration"`
	Error           interface{}       `json:"error"`
	ExtractedData   interface{}       `json:"extracted_data"`
	Format          string            `json:"format"`
	Iframes         []interface{}     `json:"iframes"`
	LogUrl          string            `json:"log_url"`
	Reason          string            `json:"reason"`
	RequestHeaders  map[string]string `json:"request_headers"`
	ResponseHeaders map[string]string `json:"response_headers"`
	Screenshots     struct {
	} `json:"screenshots"`
	Size       int         `json:"size"`
	Ssl        interface{} `json:"ssl"`
	Status     string      `json:"status"`
	StatusCode int         `json:"status_code"`
	Success    bool        `json:"success"`
	Url        string      `json:"url"`
}

type ScraperCookie struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Expires  string `json:"expires"`
	Path     string `json:"path"`
	Comment  string `json:"comment"`
	Domain   string `json:"domain"`
	MaxAge   int    `json:"max_age"`
	Secure   bool   `json:"secure"`
	HttpOnly bool   `json:"http_only"`
	Version  string `json:"version"`
	Size     int    `json:"size"`
}

func (c *ScraperCookie) ToHTTPCookie() (*http.Cookie, error) {
	var expires time.Time
	if c.Expires != "" {
		var err error
		expires, err = time.Parse("2006-01-02 15:04:05", c.Expires)
		if err != nil {
			return nil, fmt.Errorf("failed to parse cookie expiration: %w", err)
		}
	}
	return &http.Cookie{
		Name:     c.Name,
		Value:    c.Value,
		Path:     c.Path,
		Domain:   c.Domain,
		Expires:  expires,
		Secure:   c.Secure,
		HttpOnly: c.HttpOnly,
	}, nil
}

func (c *ScraperCookie) FromHTTPCookie(cookie *http.Cookie) {
	var expires string
	if !cookie.Expires.IsZero() {
		expires = cookie.Expires.Format("2006-01-02 15:04:05")
	}
	*c = ScraperCookie{
		Comment:  "",
		Domain:   cookie.Domain,
		Expires:  expires,
		HttpOnly: cookie.HttpOnly,
		MaxAge:   cookie.MaxAge,
		Name:     cookie.Name,
		Path:     cookie.Path,
		Secure:   cookie.Secure,
		Size:     len(cookie.Value),
		Value:    cookie.Value,
		Version:  "",
	}
}

func (r *ScraperResponse) ToHTTPResponse() (*http.Response, error) {
	resp := &http.Response{
		StatusCode:    r.Result.StatusCode,
		Header:        make(http.Header),
		Body:          io.NopCloser(strings.NewReader(r.Result.Content)),
		ContentLength: int64(len(r.Result.Content)),
		Close:         true,
	}

	for k, v := range r.Result.ResponseHeaders {
		resp.Header.Set(k, v)
	}

	for _, c := range r.Result.Cookies {
		cookie, err := c.ToHTTPCookie()
		if err != nil {
			return nil, err
		}
		resp.Header.Add("Set-Cookie", cookie.String())
	}

	return resp, nil
}
