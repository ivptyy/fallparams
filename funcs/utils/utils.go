package utils

import (
	"bufio"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/ImAyrix/fallparams/funcs/opt"
	"github.com/projectdiscovery/gologger"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	colorReset = "\033[0m"
	colorGreen = "\033[32m"
	colorBlue  = "\033[34m"
	colorRed   = "\033[0;31m"

	// GitHub answers this URL with a redirect to the latest release's tag page,
	// e.g. https://github.com/ImAyrix/fallparams/releases/tag/v1.0.12
	latestReleaseURL = "https://github.com/ImAyrix/fallparams/releases/latest"
)

var releaseTagRegex = regexp.MustCompile(`/releases/tag/[vV]?(\d+\.\d+\.\d+)`)

var (
	OriginalStdout *os.File = os.Stdout
	OriginalStderr *os.File = os.Stderr

	// Silent and Speak are called by crawls running in parallel.
	silenceMu    sync.Mutex
	silenceDepth int
)

func Unique(strSlice []string) []string {
	keys := make(map[string]bool)
	var list []string
	for _, entry := range strSlice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			if entry != "" {
				list = append(list, entry)
			}
		}
	}
	return list
}

func ShowBanner(version string, inputLength int, myOptions *opt.Options) {
	if !myOptions.SilentMode {
		var banner = "ICAgIF9fX19fXyAgICAgIF9fX18gICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgCiAgIC8gX19fXy9fX18gXy8gLyAvX19fICBfX19fIF9fX19fX19fX18gX19fX18gX19fICBfX19fXwogIC8gL18gIC8gX18gYC8gLyAvIF9fIFwvIF9fIGAvIF9fXy8gX18gYC8gX18gYF9fIFwvIF9fXy8KIC8gX18vIC8gL18vIC8gLyAvIC9fLyAvIC9fLyAvIC8gIC8gL18vIC8gLyAvIC8gLyAoX18gICkgCi9fLyAgICBcX18sXy9fL18vIC5fX18vXF9fLF8vXy8gICBcX18sXy9fLyAvXy8gL18vX19fXy8gIAogICAgICAgICAgICAgICAvXy8gICAgIGJ5IEBJbUF5cml4ICAgICAgICAgICAgVjEuMC4wICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgIA=="
		bannerByte, _ := base64.StdEncoding.DecodeString(banner)
		gologger.Print().Msgf("%s\n\n", strings.Replace(string(bannerByte), "1.0.0", version, 1))

		// Check Updates
		if !myOptions.DisableUpdateCheck {
			latest, err := latestVersion()
			switch {
			case err != nil:
				// A failed update check must never stop the scan.
				gologger.Info().Msgf("Update check skipped: %s", err)
			case !isOlder(version, latest):
				gologger.Info().Msgf("Installed fallparams is the %slatest%s version", colorGreen, colorReset)
			default:
				gologger.Info().Msgf("Installed fallparams is an %soutdated%s version (latest: v%s)", colorRed, colorReset, latest)
			}
		}
		gologger.Info().Msgf("Started creating a custom parameter wordlist using %d URLs", inputLength)
		if myOptions.CrawlMode {
			gologger.Info().Msgf("Crawl mode has been enabled\n")
		}
	}
}

// latestVersion returns the version of the latest fallparams release.
// The version is read from the redirect GitHub sends for latestReleaseURL, so
// no page has to be downloaded or scraped.
func latestVersion() (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(latestReleaseURL)
	if err != nil {
		// Drop the 'Get "<url>":' prefix, the cause is what matters here.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return "", fmt.Errorf("could not reach GitHub: %w", err)
	}
	defer resp.Body.Close()

	latest, ok := versionFromLocation(resp.Header.Get("Location"))
	if !ok {
		return "", fmt.Errorf("GitHub did not report a latest release (HTTP %d)", resp.StatusCode)
	}
	return latest, nil
}

// versionFromLocation extracts "1.0.12" from a release tag URL such as
// https://github.com/ImAyrix/fallparams/releases/tag/v1.0.12
func versionFromLocation(location string) (string, bool) {
	matches := releaseTagRegex.FindStringSubmatch(location)
	if len(matches) < 2 {
		return "", false
	}
	return matches[1], true
}

// isOlder reports whether version a is lower than version b, comparing the
// dot-separated parts as numbers ("1.0.9" is older than "1.0.12").
func isOlder(a string, b string) bool {
	partsA, partsB := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(partsA) && i < len(partsB); i++ {
		numA, errA := strconv.Atoi(partsA[i])
		numB, errB := strconv.Atoi(partsB[i])
		if errA != nil || errB != nil {
			// Not plain numbers: all that can be said is whether they differ.
			return a != b
		}
		if numA != numB {
			return numA < numB
		}
	}
	return len(partsA) < len(partsB)
}

func FinalMessage(options *opt.Options) {
	dat, _ := os.ReadFile(options.OutputFile)
	uniqData := strings.Join(Unique(strings.Split(string(dat), "\n")), "\n")
	_ = os.WriteFile(options.OutputFile, []byte(uniqData), 0644)

	if !options.SilentMode {
		if len(string(dat)) != 0 {
			gologger.Info().Msg(fmt.Sprintf("Parameter wordlist %ssuccessfully%s generated and saved to %s%s%s [%d unique parameters]",
				colorGreen, colorReset, colorBlue, options.OutputFile, colorReset, len(strings.Split(uniqData, "\n"))))
		} else {
			gologger.Error().Msg("I'm sorry, but I couldn't find any parameters :(")
		}
	}
	if len(string(dat)) == 0 {
		_ = os.Remove(options.OutputFile)
	}
}

func CheckError(e error) {
	if e != nil {
		// Crawls in other threads may have the output silenced, and a fatal
		// error has to be seen.
		restoreOutput()
		gologger.Fatal().Msg(e.Error())
	}
}

func restoreOutput() {
	silenceMu.Lock()
	defer silenceMu.Unlock()
	os.Stdout = OriginalStdout
	os.Stderr = OriginalStderr
}

// Silent discards everything written to os.Stdout and os.Stderr until the
// matching Speak. Calls nest: the output comes back only when every crawl that
// asked for silence has finished.
func Silent() {
	silenceMu.Lock()
	defer silenceMu.Unlock()
	silenceDepth++
	if silenceDepth == 1 {
		// If the null device cannot be opened the crawl is merely noisier.
		if devNull, err := os.Open(os.DevNull); err == nil {
			os.Stdout = devNull
			os.Stderr = devNull
		}
	}
}

func Speak() {
	silenceMu.Lock()
	defer silenceMu.Unlock()
	if silenceDepth > 0 {
		silenceDepth--
	}
	if silenceDepth == 0 {
		os.Stdout = OriginalStdout
		os.Stderr = OriginalStderr
	}
}

func MyRegex(myRegex string, response string, indexes []int) []string {
	r, e := regexp.Compile(myRegex)
	CheckError(e)
	allName := r.FindAllStringSubmatch(response, -1)
	var finalResult []string
	for _, index := range indexes {
		for _, v := range allName {
			if v[index] != "" {
				finalResult = append(finalResult, v[index])
			}
		}
	}
	return finalResult
}

func ParseHttpRequest(options *opt.Options) []string {
	var allUrls []string
	file, err := os.Open(options.InputHttpRequest)
	CheckError(err)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) == 0 {
		gologger.Fatal().Msgf("The request file %s is empty", options.InputHttpRequest)
	}
	if strings.Contains(lines[0], "HTTP/2") {
		lines[0] = strings.Replace(lines[0], "HTTP/2", "HTTP/1.1", 1)
	}

	request, err := http.ReadRequest(bufio.NewReader(strings.NewReader(strings.Join(lines, "\n"))))
	CheckError(err)

	host := request.Host
	scheme := "http"
	if request.TLS != nil {
		scheme = "https"
	}
	fullURL := fmt.Sprintf("%s://%s%s", scheme, host, request.URL.RequestURI())
	allUrls = append(allUrls, fullURL)

	var headers []string
	for key, values := range request.Header {
		for _, value := range values {
			headers = append(headers, fmt.Sprintf("%s: %s", key, value))
		}
	}

	var body string
	if request.Body != nil {
		bodyBytes, err := ioutil.ReadAll(request.Body)
		CheckError(err)
		body = string(bodyBytes)
		request.Body = ioutil.NopCloser(strings.NewReader(body))
	}

	options.CustomHeaders = append(options.CustomHeaders, headers...)
	options.RequestHttpMethod = request.Method
	options.RequestBody = body

	return allUrls
}
