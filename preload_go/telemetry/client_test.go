package telemetry

// func TestMetricSender_Success(t *testing.T) {
// 	var headers map[string][]string
// 	var content []byte
// 	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		headers = r.Header
// 		defer r.Body.Close()
// 		var err error
// 		content, err = io.ReadAll(r.Body)
// 		if err != nil {
// 			w.WriteHeader(http.StatusBadRequest)
// 			return
// 		}
// 		if bytes.Index(content, []byte("xyzzy")) != -1 {
// 			w.WriteHeader(http.StatusBadRequest)
// 			return
// 		}
// 		w.WriteHeader(http.StatusOK)
// 	}))
// 	defer server.Close()
// 	c := NewClient(ClientConfig{
// 		URL: server.URL,
// 	}, zap.NewNop())
// 	c.Submitter.(*InstruTelSubmitter).Client = server.Client()
// 	ms := MetricSender{
// 		InstruTelClient: c,
// 		seqID:           0,
// 	}
// 	ms.StatsClient = &statsd.NoOpClient{}
// 	data := []struct {
// 		name                string
// 		f                   func(ctx context.Context, platform Platform, info TelemetryInfo) error
// 		seqID               int64
// 		si                  ServiceInfo
// 		ti                  TracerInfo
// 		p                   Platform
// 		expectedApplication Application
// 		expectedPayload     map[string]interface{}
// 		errMsg              string
// 	}{
// 		{
// 			name:  "direct_success",
// 			f:     ms.Success,
// 			seqID: 1,
// 			si: ServiceInfo{
// 				Service: "my_service",
// 				Env:     "prod",
// 				Version: "1.0",
// 			},
// 			ti: TracerInfo{
// 				Language:        "java",
// 				TracerVersion:   "1.15",
// 				LanguageVersion: "17",
// 			},
// 			p: Direct,
// 			expectedApplication: Application{
// 				ServiceName:     "my_service",
// 				Env:             "prod",
// 				ServiceVersion:  "1.0",
// 				TracerVersion:   "1.15",
// 				LanguageName:    "jvm",
// 				LanguageVersion: "17",
// 			},
// 			expectedPayload: map[string]interface{}{
// 				"lib_language": "jvm",
// 				"lib_version":  "1.15",
// 				"namespace":    "tracers",
// 				"series": []interface{}{
// 					map[string]interface{}{
// 						"common": true,
// 						"metric": "host_lib_injection.success",
// 						"points": []interface{}{
// 							[]interface{}{
// 								1.67155063e+09,
// 								1,
// 							},
// 						},
// 						"tags": nil,
// 						"type": "count"},
// 				},
// 			},
// 		},
// 		{
// 			name:  "docker_success",
// 			f:     ms.Success,
// 			seqID: 2,
// 			si: ServiceInfo{
// 				Service: "my_service2",
// 				Env:     "dev",
// 				Version: "2.0",
// 			},
// 			ti: TracerInfo{
// 				Language:        "node",
// 				TracerVersion:   "1.10",
// 				LanguageVersion: "18",
// 			},
// 			p: Docker,
// 			expectedApplication: Application{
// 				ServiceName:     "my_service2",
// 				Env:             "dev",
// 				ServiceVersion:  "2.0",
// 				TracerVersion:   "1.10",
// 				LanguageName:    "nodejs",
// 				LanguageVersion: "18",
// 			},
// 			expectedPayload: map[string]interface{}{
// 				"lib_language": "nodejs",
// 				"lib_version":  "1.10",
// 				"namespace":    "tracers",
// 				"series": []interface{}{
// 					map[string]interface{}{
// 						"common": true,
// 						"metric": "docker_lib_injection.success",
// 						"points": []interface{}{
// 							[]interface{}{
// 								1.67155063e+09,
// 								1,
// 							},
// 						},
// 						"tags": nil,
// 						"type": "count"},
// 				},
// 			},
// 		},
// 		{
// 			name:  "direct_failure",
// 			f:     ms.Failure,
// 			seqID: 3,
// 			si: ServiceInfo{
// 				Service: "my_service",
// 				Env:     "prod",
// 				Version: "1.0",
// 			},
// 			ti: TracerInfo{
// 				Language:        "java",
// 				TracerVersion:   "1.15",
// 				LanguageVersion: "17",
// 			},
// 			p: Direct,
// 			expectedApplication: Application{
// 				ServiceName:     "my_service",
// 				Env:             "prod",
// 				ServiceVersion:  "1.0",
// 				TracerVersion:   "1.15",
// 				LanguageName:    "jvm",
// 				LanguageVersion: "17",
// 			},
// 			expectedPayload: map[string]interface{}{
// 				"lib_language": "jvm",
// 				"lib_version":  "1.15",
// 				"namespace":    "tracers",
// 				"series": []interface{}{
// 					map[string]interface{}{
// 						"common": true,
// 						"metric": "host_lib_injection.failure",
// 						"points": []interface{}{
// 							[]interface{}{
// 								1.67155063e+09,
// 								1,
// 							},
// 						},
// 						"tags": nil,
// 						"type": "count"},
// 				},
// 			},
// 		},
// 		{
// 			name:  "docker_failure",
// 			f:     ms.Failure,
// 			seqID: 4,
// 			si: ServiceInfo{
// 				Service: "my_service2",
// 				Env:     "dev",
// 				Version: "2.0",
// 			},
// 			ti: TracerInfo{
// 				Language:        "node",
// 				TracerVersion:   "1.10",
// 				LanguageVersion: "18",
// 			},
// 			p: Docker,
// 			expectedApplication: Application{
// 				ServiceName:     "my_service2",
// 				Env:             "dev",
// 				ServiceVersion:  "2.0",
// 				TracerVersion:   "1.10",
// 				LanguageName:    "nodejs",
// 				LanguageVersion: "18",
// 			},
// 			expectedPayload: map[string]interface{}{
// 				"lib_language": "nodejs",
// 				"lib_version":  "1.10",
// 				"namespace":    "tracers",
// 				"series": []interface{}{
// 					map[string]interface{}{
// 						"common": true,
// 						"metric": "docker_lib_injection.failure",
// 						"points": []interface{}{
// 							[]interface{}{
// 								1.67155063e+09,
// 								1,
// 							},
// 						},
// 						"tags": nil,
// 						"type": "count"},
// 				},
// 			},
// 		},
// 		{
// 			name:  "server_error",
// 			f:     ms.Failure,
// 			seqID: 5,
// 			si: ServiceInfo{
// 				Service: "my_service2",
// 				Env:     "dev",
// 				Version: "2.0",
// 			},
// 			ti: TracerInfo{
// 				Language:        "node",
// 				TracerVersion:   "1.10",
// 				LanguageVersion: "18",
// 			},
// 			p:      Platform("xyzzy"),
// 			errMsg: `bad HTTP response status 400`,
// 		},
// 	}
// 	expectedHeaders := map[string]string{
// 		"Content-Type":              "application/json",
// 		"Dd-Telemetry-Api-Version":  "v1",
// 		"Dd-Telemetry-Request-Type": "generate-metrics",
// 	}
// 	expectedRequest := Request{
// 		APIVersion:  "v1",
// 		RequestType: "generate-metrics",
// 		TracerTime:  1671550630,
// 		RuntimeID:   "f057f421-b31a-41c2-9089-43f8b18bfa5b",
// 		Host: Host{
// 			ContainerID:   "",
// 			Hostname:      "COMP-R7KPQVHGGQ",
// 			OS:            "darwin",
// 			OSVersion:     "13.1",
// 			Architecture:  runtime.GOARCH,
// 			KernelName:    "",
// 			KernelRelease: "",
// 			KernelVersion: "",
// 		},
// 	}

// 	for _, d := range data {
// 		t.Run(d.name, func(t *testing.T) {
// 			err := d.f(context.Background(), d.p, TelemetryInfo{Si: d.si, Ti: d.ti})
// 			if err != nil {
// 				if err.Error() != d.errMsg {
// 					t.Fatal(err)
// 				}
// 				return
// 			}

// 			// check that headers have expected values
// 			for k, v := range expectedHeaders {
// 				val, ok := headers[k]
// 				if !ok {
// 					t.Error("missing header", k)
// 					continue
// 				}
// 				if len(val) != 1 {
// 					t.Error("duplicate values for header", k, val)
// 				}
// 				if v != val[0] {
// 					t.Error("unexpected value for header", k, "expected", v, "got", val[0])
// 				}
// 			}

// 			expectedRequest.SeqID = d.seqID
// 			expectedRequest.Application = d.expectedApplication
// 			expectedRequest.Payload = d.expectedPayload

// 			var out Request
// 			err = json.Unmarshal(content, &out)
// 			if err != nil {
// 				t.Fatal(err)
// 			}
// 			if diff := cmp.Diff(out, expectedRequest,
// 				cmp.FilterPath(func(path cmp.Path) bool {
// 					return path.String() == "TracerTime"
// 				}, cmp.Ignore()),
// 				cmp.FilterPath(func(path cmp.Path) bool {
// 					return path.String() == "RuntimeID"
// 				}, cmp.Ignore()),
// 				cmp.FilterPath(func(path cmp.Path) bool {
// 					return path.String() == "Host"
// 				}, cmp.Ignore()),
// 				cmp.FilterPath(func(path cmp.Path) bool {
// 					return path.GoString() == `{telemetry.Request}.Payload.(map[string]any)["series"].([]any)[0].(map[string]any)["points"].([]any)[0]`
// 				}, cmp.Ignore(),
// 				)); diff != "" {
// 				t.Error(diff)
// 			}
// 		})
// 	}
// }
