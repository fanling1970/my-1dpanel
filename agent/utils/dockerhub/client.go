// Package dockerhub checks OCI registry metadata without downloading image layers.
package dockerhub

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/distribution/reference"
)

const dockerHubRegistryURL = "https://registry-1.docker.io"

const manifestAccept = "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json"

// Ref describes a normalized OCI reference. Host is always present (docker.io for Hub images).
type Ref struct {
	Host       string
	Repository string
	Tag        string
	Digest     string
}

func ParseReference(raw string) (Ref, bool) {
	named, err := reference.ParseNormalizedNamed(raw)
	if err != nil {
		return Ref{}, false
	}
	ref := Ref{Host: reference.Domain(named), Repository: reference.Path(named)}
	if digested, ok := named.(reference.Digested); ok {
		ref.Digest = digested.Digest().String()
	}
	if tagged, ok := named.(reference.Tagged); ok {
		ref.Tag = tagged.Tag()
	}
	if ref.Tag == "" && ref.Digest == "" {
		ref.Tag = "latest"
	}
	return ref, true
}

func (r Ref) Tagged(tag string) string {
	return r.Host + "/" + r.Repository + ":" + tag
}

func (r Ref) String() string {
	if r.Digest != "" {
		return r.Host + "/" + r.Repository + "@" + r.Digest
	}
	return r.Tagged(r.Tag)
}

type Client struct {
	HTTP       *http.Client
	host       string
	base       string
	repository string
	username   string
	password   string
	token      string
	basicAuth  bool
	authTried  bool
}

type Platform struct{ OS, Architecture, Variant string }
type Target struct {
	Tag             string
	Digest          string // Platform-specific manifest digest.
	ReferenceDigest string // Tag target: an image index or a single-platform manifest.
	ConfigDigest    string // Image configuration digest used by the classic Docker image store.
}

func New(ctx context.Context, ref Ref, username, password string, httpClient *http.Client) (*Client, error) {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	base := "https://" + ref.Host
	if ref.Host == "docker.io" {
		base = dockerHubRegistryURL
	}
	return &Client{HTTP: httpClient, host: ref.Host, base: base, repository: ref.Repository, username: username, password: password}, nil
}

func (c *Client) do(ctx context.Context, endpoint string) (*http.Response, error) {
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", manifestAccept)
		switch {
		case c.token != "":
			req.Header.Set("Authorization", "Bearer "+c.token)
		case c.basicAuth:
			req.SetBasicAuth(c.username, c.password)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusUnauthorized || c.authTried {
			return resp, nil
		}
		challenge := resp.Header.Get("WWW-Authenticate")
		resp.Body.Close()
		c.authTried = true
		if err := c.authenticate(ctx, challenge); err != nil {
			return nil, err
		}
	}
	return nil, fmt.Errorf("registry %s: authentication retry failed", c.host)
}

func (c *Client) authenticate(ctx context.Context, challenge string) error {
	scheme, params := parseChallenge(challenge)
	switch strings.ToLower(scheme) {
	case "basic":
		c.basicAuth = true
		if c.username == "" {
			return fmt.Errorf("registry %s requires authentication", c.host)
		}
		return nil
	case "bearer":
		realm := params["realm"]
		if realm == "" {
			return fmt.Errorf("registry %s returned an invalid authentication challenge", c.host)
		}
		values := url.Values{}
		if service := params["service"]; service != "" {
			values.Set("service", service)
		}
		scope := params["scope"]
		if scope == "" {
			scope = "repository:" + c.repository + ":pull"
		}
		values.Set("scope", scope)
		endpoint := realm
		if strings.Contains(endpoint, "?") {
			endpoint += "&" + values.Encode()
		} else {
			endpoint += "?" + values.Encode()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		if c.username != "" {
			req.SetBasicAuth(c.username, c.password)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return fmt.Errorf("registry %s requires authentication", c.host)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("registry %s authentication: HTTP %d", c.host, resp.StatusCode)
		}
		var body struct {
			Token       string `json:"token"`
			AccessToken string `json:"access_token"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
			return err
		}
		c.token = body.Token
		if c.token == "" {
			c.token = body.AccessToken
		}
		if c.token == "" {
			return fmt.Errorf("registry %s returned an empty token", c.host)
		}
		return nil
	default:
		return fmt.Errorf("registry %s requires authentication", c.host)
	}
}

func parseChallenge(header string) (string, map[string]string) {
	params := map[string]string{}
	header = strings.TrimSpace(header)
	index := strings.Index(header, " ")
	if index <= 0 {
		return header, params
	}
	scheme := header[:index]
	for _, part := range strings.Split(header[index+1:], ",") {
		part = strings.TrimSpace(part)
		eq := strings.Index(part, "=")
		if eq <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(part[:eq]))
		value := strings.Trim(strings.TrimSpace(part[eq+1:]), `"`)
		params[key] = value
	}
	return scheme, params
}

func (c *Client) get(ctx context.Context, endpoint string, result interface{}) (http.Header, error) {
	resp, err := c.do(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry %s metadata: HTTP %d", c.host, resp.StatusCode)
	}
	err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(result)
	return resp.Header, err
}

func (c *Client) Tags(ctx context.Context) ([]string, error) {
	endpoint := c.base + "/v2/" + c.repository + "/tags/list?n=1000"
	var tags []string
	for page := 0; page < 100; page++ {
		var body struct {
			Tags []string `json:"tags"`
		}
		headers, err := c.get(ctx, endpoint, &body)
		if err != nil {
			return nil, err
		}
		tags = append(tags, body.Tags...)
		link := headers.Get("Link")
		if link == "" {
			return tags, nil
		}
		start, end := strings.Index(link, "<"), strings.Index(link, ">")
		if start < 0 || end <= start {
			return nil, fmt.Errorf("invalid registry pagination")
		}
		base, _ := url.Parse(c.base)
		next, err := base.Parse(link[start+1 : end])
		if err != nil || next.Host != base.Host || next.Path != "/v2/"+c.repository+"/tags/list" {
			return nil, fmt.Errorf("invalid registry pagination URL")
		}
		endpoint = next.String()
	}
	return nil, fmt.Errorf("registry tag pagination limit exceeded")
}

type manifest struct {
	Config struct {
		Digest string `json:"digest"`
	} `json:"config"`
	Manifests []struct {
		Digest   string `json:"digest"`
		Platform struct {
			OS           string `json:"os"`
			Architecture string `json:"architecture"`
			Variant      string `json:"variant"`
		} `json:"platform"`
	} `json:"manifests"`
}

// Exists checks whether a manifest digest is present in the registry.
func (c *Client) Exists(ctx context.Context, digest string) (bool, error) {
	resp, err := c.do(ctx, c.base+"/v2/"+c.repository+"/manifests/"+url.PathEscape(digest))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("registry %s manifest: HTTP %d", c.host, resp.StatusCode)
	}
}

func (c *Client) Resolve(ctx context.Context, tag string, platform Platform) (Target, bool, error) {
	var m manifest
	headers, err := c.get(ctx, c.base+"/v2/"+c.repository+"/manifests/"+url.PathEscape(tag), &m)
	if err != nil {
		return Target{}, false, err
	}
	referenceDigest := headers.Get("Docker-Content-Digest")
	digest := referenceDigest
	if len(m.Manifests) > 0 {
		digest = ""
		for _, item := range m.Manifests {
			if item.Platform.OS == platform.OS && item.Platform.Architecture == platform.Architecture && normalizedVariant(platform.Architecture, item.Platform.Variant) == normalizedVariant(platform.Architecture, platform.Variant) {
				digest = item.Digest
				break
			}
		}
		if digest == "" {
			return Target{}, false, nil
		}
		m = manifest{}
		if _, err := c.get(ctx, c.base+"/v2/"+c.repository+"/manifests/"+url.PathEscape(digest), &m); err != nil {
			return Target{}, false, err
		}
	}
	if m.Config.Digest == "" {
		return Target{}, false, fmt.Errorf("unsupported registry manifest")
	}
	var config struct {
		OS           string `json:"os"`
		Architecture string `json:"architecture"`
		Variant      string `json:"variant"`
	}
	if _, err := c.get(ctx, c.base+"/v2/"+c.repository+"/blobs/"+url.PathEscape(m.Config.Digest), &config); err != nil {
		return Target{}, false, err
	}
	if config.OS != platform.OS || config.Architecture != platform.Architecture || (platform.Variant != "" && config.Variant != "" && config.Variant != platform.Variant) {
		return Target{}, false, nil
	}
	return Target{Tag: tag, Digest: digest, ReferenceDigest: referenceDigest, ConfigDigest: m.Config.Digest}, true, nil
}

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)(?:\.(\d+))?(-[a-zA-Z][a-zA-Z0-9_.-]*)?$`)
var prereleasePattern = regexp.MustCompile(`(?i)(^|[-_.])(alpha|beta|rc|dev|nightly|edge|test|unstable|preview)([0-9_.-]|$)`)

type version struct {
	numbers [3]uint64
	parts   int
	variant string
}

func parseVersion(tag string) (version, bool) {
	m := versionPattern.FindStringSubmatch(tag)
	if m == nil || prereleasePattern.MatchString(m[4]) {
		return version{}, false
	}
	v := version{parts: 2, variant: m[4]}
	for i := 0; i < 3; i++ {
		if m[i+1] != "" {
			n, err := strconv.ParseUint(m[i+1], 10, 64)
			if err != nil {
				return version{}, false
			}
			v.numbers[i] = n
		}
	}
	if m[3] != "" {
		v.parts = 3
	}
	return v, true
}
func greater(a, b version) bool {
	for i := 0; i < 3; i++ {
		if a.numbers[i] != b.numbers[i] {
			return a.numbers[i] > b.numbers[i]
		}
	}
	return false
}

// Candidates preserves the current tag's major version, variant and precision. Unknown/floating
// tags are checked only for content changes, never guessed from upload dates.
func Candidates(current string, tags []string) []string {
	baseline, ok := parseVersion(current)
	if !ok {
		return []string{current}
	}
	type candidate struct {
		tag     string
		version version
	}
	candidates := []candidate{}
	seen := map[string]bool{}
	for _, tag := range tags {
		v, valid := parseVersion(tag)
		if valid && v.numbers[0] == baseline.numbers[0] && v.parts == baseline.parts && v.variant == baseline.variant && greater(v, baseline) && !seen[tag] {
			candidates = append(candidates, candidate{tag: tag, version: v})
			seen[tag] = true
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.version.numbers == b.version.numbers {
			return a.tag < b.tag
		}
		return greater(a.version, b.version)
	})
	result := make([]string, 0, len(candidates)+1)
	for _, candidate := range candidates {
		result = append(result, candidate.tag)
	}
	return append(result, current)
}

func NeedsTags(tag string) bool { _, ok := parseVersion(tag); return ok }

func normalizedVariant(architecture, variant string) string {
	if architecture == "arm64" && variant == "" {
		return "v8"
	}
	return variant
}
