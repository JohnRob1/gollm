package transpile_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"gollm/decision/noul"
	"gollm/transpile"
)

type liveCase struct {
	name     string
	src      string
	wantSubs []string
}

func mkIndexSame(varName, elemS string, dist []string, wantKey string) liveCase {
	fields := append(append([]string(nil), dist...), wantKey)
	src := fmt.Sprintf(`package p

import "gollm/decide"

type %s struct { %s string }
func f(xs []%s) map[string]%s {
	%s := decide.From[map[string]%s](xs)
	return %s
}`, elemS, strings.Join(fields, ", "), elemS, elemS, varName, elemS, varName)
	return liveCase{
		name:     fmt.Sprintf("index %s (%s.%s)", varName, elemS, wantKey),
		src:      src,
		wantSubs: []string{fmt.Sprintf("make(map[string]%s, len(xs))", elemS), fmt.Sprintf("[item.%s] = item", wantKey)},
	}
}

func mkIndexAdapt(varName, srcS, dstS string, srcDist []string, srcKey, srcValField, dstKeyField, dstValField string) liveCase {
	// Source has distractors + srcKey + srcValField; Destination has dstKeyField + dstValField.
	fields := append(append([]string(nil), srcDist...), srcValField, srcKey)
	src := fmt.Sprintf(`package p

import "gollm/decide"

type %s struct { %s string }
type %s struct { %s, %s string }
func f(xs []%s) map[string]%s {
	%s := decide.From[map[string]%s](xs)
	return %s
}`, srcS, strings.Join(fields, ", "), dstS, dstKeyField, dstValField, srcS, dstS, varName, dstS, varName)
	return liveCase{
		name: fmt.Sprintf("index+adapt %s (%s->%s)", varName, srcS, dstS),
		src:  src,
		wantSubs: []string{
			fmt.Sprintf("make(map[string]%s, len(xs))", dstS),
			fmt.Sprintf("[item.%s] = %s{", srcKey, dstS),
			fmt.Sprintf("%s: item.%s", dstKeyField, srcKey),
			fmt.Sprintf("%s: item.%s", dstValField, srcValField),
		},
	}
}

func mkSliceAdaptCase(srcS, dstS string, srcDist []string, srcF1, dstF1, srcF2, dstF2 string) liveCase {
	fields := append(append([]string(nil), srcDist...), srcF1, srcF2)
	src := fmt.Sprintf(`package p

import "gollm/decide"

type %s struct { %s string }
type %s struct { %s, %s string }
func f(xs []%s) []%s {
	return decide.Slice[%s](xs)
}`, srcS, strings.Join(fields, ", "), dstS, dstF1, dstF2, srcS, dstS, dstS)
	return liveCase{
		name: fmt.Sprintf("slice+adapt []%s <- []%s", dstS, srcS),
		src:  src,
		wantSubs: []string{
			fmt.Sprintf("make([]%s, len(xs))", dstS),
			fmt.Sprintf("%s: item.%s", dstF1, srcF1),
			fmt.Sprintf("%s: item.%s", dstF2, srcF2),
		},
	}
}

func mkNestedIndex(varName, outerS, midF, midS string, outDist, midDist []string, wantLeaf string) liveCase {
	of := strings.Join(outDist, ", ") + " string; " + midF + " " + midS
	mf := strings.Join(append(append([]string(nil), midDist...), wantLeaf), ", ") + " string"
	src := fmt.Sprintf(`package p

import "gollm/decide"

type %s struct { %s }
type %s struct { %s }
func f(xs []%s) map[string]%s {
	%s := decide.From[map[string]%s](xs)
	return %s
}`, midS, mf, outerS, of, outerS, outerS, varName, outerS, varName)
	return liveCase{
		name: fmt.Sprintf("nested-index %s (%s.%s.%s)", varName, outerS, midF, wantLeaf),
		src:  src,
		wantSubs: []string{
			fmt.Sprintf("make(map[string]%s, len(xs))", outerS),
			fmt.Sprintf("[item.%s.%s] = item", midF, wantLeaf),
		},
	}
}

func buildIndexAndMap100() []liveCase {
	var cs []liveCase

	// 1. 35 slice -> map[string]SameStruct indexing cases (key field placed LAST)
	sameSpecs := []struct {
		v, elem string
		dist    []string
		key     string
	}{
		{"usersByEmail", "User", []string{"Bio", "Locale"}, "EmailAddr"},
		{"usersByID", "User", []string{"Bio", "Locale"}, "UserID"},
		{"ordersByID", "Order", []string{"Note", "Currency"}, "OrderID"},
		{"parcelsByTracking", "Parcel", []string{"Carrier", "Weight"}, "TrackingNumber"},
		{"serversByHostname", "Server", []string{"Region", "Kernel"}, "Hostname"},
		{"webhooksBySignature", "Webhook", []string{"Agent", "Payload"}, "XHubSignature"},
		{"paymentsByCurrency", "Payment", []string{"Note", "Ref"}, "CurrencyCode"},
		{"localesByLanguage", "Locale", []string{"Country", "Zone"}, "LanguageCode"},
		{"contactsByPhone", "Contact", []string{"City", "Note"}, "PhoneNumber"},
		{"sessionsByToken", "Session", []string{"Issuer", "Scope"}, "AccessToken"},
		{"addressesByPostalCode", "Address", []string{"City", "Country"}, "ZipCode"},
		{"reposByBranch", "Repo", []string{"Owner", "URL"}, "DefaultBranch"},
		{"devicesBySerial", "Device", []string{"Vendor", "Model"}, "SerialNumber"},
		{"itemsBySKU", "Item", []string{"Title", "Brand"}, "ProductSKU"},
		{"commitsBySHA", "Commit", []string{"Author", "Message"}, "CommitSHA"},
		{"issuesByAssignee", "Issue", []string{"Reporter", "Title"}, "AssignedUser"},
		{"issuesByPriority", "Issue", []string{"Reporter", "Title"}, "PriorityLevel"},
		{"logsBySeverity", "LogRow", []string{"Host", "Message"}, "LogLevel"},
		{"logsByTimestamp", "LogRow", []string{"Host", "Message"}, "CreatedAt"},
		{"orgsByDomain", "Org", []string{"Plan", "Region"}, "PrimaryDomain"},
		{"orgsByPlan", "Org", []string{"Domain", "Owner"}, "PlanTier"},
		{"staffByDepartment", "Staff", []string{"Badge", "Office"}, "DeptName"},
		{"staffByManager", "Staff", []string{"Badge", "Office"}, "ManagerName"},
		{"alertsByChannel", "Alert", []string{"Format", "Prefix"}, "SlackChannel"},
		{"secretsByKey", "Secret", []string{"Path", "Owner"}, "SecretKey"},
		{"secretsByVersion", "Secret", []string{"Path", "Owner"}, "KeyVersion"},
		{"devicesByFirmware", "Device", []string{"Vendor", "Serial"}, "FirmwareVersion"},
		{"devicesByModel", "Device", []string{"Vendor", "Serial"}, "ModelName"},
		{"projectsByLicense", "Project", []string{"Owner", "Homepage"}, "LicenseName"},
		{"metricsByUnit", "Metric", []string{"Source", "Host"}, "UnitName"},
		{"chargesByBrand", "Charge", []string{"Receipt", "Note"}, "CardBrand"},
		{"chargesByReceipt", "Charge", []string{"Brand", "Currency"}, "ReceiptURL"},
		{"postsByHeadline", "Post", []string{"Slug", "Body"}, "Title"},
		{"postsBySummary", "Post", []string{"Slug", "Author"}, "ShortSummary"},
		{"regionsByTimezone", "Region", []string{"Currency", "Country"}, "TimeZoneName"},
	}
	for _, s := range sameSpecs {
		cs = append(cs, mkIndexSame(s.v, s.elem, s.dist, s.key))
	}

	// 2. 35 slice -> map[string]AdaptedDTO (index + struct adapt in one pass)
	adaptSpecs := []struct {
		v, srcS, dstS         string
		dist                  []string
		sKey, sVal, dKey, dVal string
	}{
		{"usersByEmail", "UserRow", "UserDTO", []string{"PasswordHash", "Locale"}, "EmailAddr", "DisplayName", "Email", "Name"},
		{"usersByID", "UserRow", "UserDTO", []string{"PasswordHash", "Locale"}, "UserID", "EmailAddr", "ID", "Email"},
		{"productsBySKU", "CatalogRow", "ProductDTO", []string{"Brand", "Warehouse"}, "ProductSKU", "LongDescription", "SKU", "Description"},
		{"ticketsByAssignee", "IssueRow", "TicketDTO", []string{"Reporter", "Sprint"}, "AssignedUser", "PriorityLevel", "Assignee", "Priority"},
		{"alertsBySeverity", "LogRow", "AlertDTO", []string{"Host", "Pod"}, "LogLevel", "AlertMessage", "Severity", "Message"},
		{"shipmentsByTracking", "ParcelRow", "ShipmentDTO", []string{"Weight", "Batch"}, "TrackingNumber", "ZipCode", "Tracking", "PostalCode"},
		{"sessionsByToken", "AuthRow", "SessionDTO", []string{"Issuer", "Scope"}, "AccessToken", "UserID", "Token", "UserID"},
		{"devicesBySerial", "HwRow", "DeviceDTO", []string{"Vendor", "Batch"}, "SerialNumber", "FirmwareVersion", "Serial", "Firmware"},
		{"devicesByModel", "HwRow", "DeviceDTO", []string{"Vendor", "Batch"}, "ModelName", "SerialNumber", "Model", "Serial"},
		{"orgsByDomain", "OrgRow", "TenantDTO", []string{"Owner", "Region"}, "PrimaryDomain", "PlanTier", "Domain", "Plan"},
		{"staffByDepartment", "StaffRow", "EmployeeDTO", []string{"Badge", "Floor"}, "DeptName", "ManagerName", "Department", "Manager"},
		{"reposByBranch", "GitRow", "RepoDTO", []string{"Owner", "Remote"}, "DefaultBranch", "LicenseName", "Branch", "License"},
		{"paymentsByCurrency", "ChargeRow", "ReceiptDTO", []string{"Note", "Ref"}, "CurrencyCode", "ReceiptURL", "Currency", "Receipt"},
		{"contactsByPhone", "ContactRow", "ProfileDTO", []string{"City", "Note"}, "PhoneNumber", "EmailAddr", "Phone", "Email"},
		{"accountsByAvatar", "AcctRow", "ProfileDTO", []string{"Bio", "Locale"}, "AvatarURL", "DisplayName", "Avatar", "Name"},
		{"postsByHeadline", "PostRow", "ArticleDTO", []string{"Slug", "Body"}, "Title", "ShortSummary", "Headline", "Summary"},
		{"buildsByCommit", "JobRow", "BuildDTO", []string{"Runner", "Branch"}, "CommitSHA", "BuildStatus", "Commit", "Status"},
		{"secretsByKey", "VaultRow", "SecretDTO", []string{"Path", "Owner"}, "SecretKey", "KeyVersion", "Key", "Version"},
		{"commentsByAuthor", "NoteRow", "CommentDTO", []string{"Thread", "Tag"}, "AuthorName", "BodyText", "Author", "Body"},
		{"localesByLanguage", "LocaleRow", "LocaleDTO", []string{"Currency", "Country"}, "LanguageCode", "TimeZoneName", "Language", "Timezone"},
		{"webhooksBySignature", "HdrRow", "WebhookDTO", []string{"Agent", "Accept"}, "XHubSignature", "ContentType", "Signature", "ContentType"},
		{"errorsByStatus", "UpstreamErr", "APIErr", []string{"TraceID", "Endpoint"}, "StatusText", "AlertMessage", "Status", "Message"},
		{"customersByAddress", "CustRow", "InvoiceDTO", []string{"Note", "Tier"}, "StreetAddress", "EmailAddr", "Address", "Email"},
		{"serversByHost", "SrvRow", "ConfigDTO", []string{"Region", "Env"}, "Hostname", "BaseURL", "Host", "Endpoint"},
		{"samplesByUnit", "SampleRow", "MetricDTO", []string{"Source", "Cluster"}, "UnitName", "Hostname", "Unit", "Host"},
		{"alertsByChannel", "NotifyRow", "AlertDTO", []string{"Format", "Prefix"}, "SlackChannel", "AlertMessage", "Channel", "Message"},
		{"chargesByBrand", "ChargeRow", "PayDTO", []string{"Note", "Ref"}, "CardBrand", "CurrencyCode", "Brand", "Currency"},
		{"jobsByDuration", "JobRow", "BuildDTO", []string{"Runner", "Branch"}, "ElapsedTime", "CommitSHA", "Duration", "Commit"},
		{"logsByTimestamp", "LogRow", "EventDTO", []string{"Host", "Pod"}, "CreatedAt", "LogLevel", "Timestamp", "Severity"},
		{"ordersByCustomerID", "OrderRow", "SummaryDTO", []string{"Note", "Channel"}, "CustomerID", "OrderID", "CustomerID", "OrderID"},
		{"usersByName", "UserRow", "UserDTO", []string{"PasswordHash", "Locale"}, "DisplayName", "UserID", "Name", "ID"},
		{"itemsByDescription", "CatalogRow", "ProductDTO", []string{"Brand", "Warehouse"}, "LongDescription", "ProductSKU", "Description", "SKU"},
		{"ticketsByPriority", "IssueRow", "TicketDTO", []string{"Reporter", "Sprint"}, "PriorityLevel", "AssignedUser", "Priority", "Assignee"},
		{"shipmentsByPostalCode", "ParcelRow", "ShipmentDTO", []string{"Weight", "Batch"}, "ZipCode", "TrackingNumber", "PostalCode", "Tracking"},
		{"buildsByStatus", "JobRow", "BuildDTO", []string{"Runner", "Branch"}, "BuildStatus", "CommitSHA", "Status", "Commit"},
	}
	for _, a := range adaptSpecs {
		cs = append(cs, mkIndexAdapt(a.v, a.srcS, a.dstS, a.dist, a.sKey, a.sVal, a.dKey, a.dVal))
	}

	// 3. 15 []DstStruct <- []SrcStruct slice adaptation cases
	sliceSpecs := []struct {
		srcS, dstS         string
		dist               []string
		s1, d1, s2, d2 string
	}{
		{"UserRow", "UserDTO", []string{"PasswordHash", "Locale"}, "UserID", "ID", "EmailAddr", "Email"},
		{"CatalogRow", "ProductDTO", []string{"Brand", "Warehouse"}, "ProductSKU", "SKU", "LongDescription", "Description"},
		{"IssueRow", "TicketDTO", []string{"Reporter", "Sprint"}, "AssignedUser", "Assignee", "PriorityLevel", "Priority"},
		{"LogRow", "AlertDTO", []string{"Host", "Pod"}, "LogLevel", "Severity", "AlertMessage", "Message"},
		{"ParcelRow", "ShipmentDTO", []string{"Weight", "Batch"}, "TrackingNumber", "Tracking", "ZipCode", "PostalCode"},
		{"HwRow", "DeviceDTO", []string{"Vendor", "Batch"}, "SerialNumber", "Serial", "FirmwareVersion", "Firmware"},
		{"OrgRow", "TenantDTO", []string{"Owner", "Region"}, "PrimaryDomain", "Domain", "PlanTier", "Plan"},
		{"StaffRow", "EmployeeDTO", []string{"Badge", "Floor"}, "DeptName", "Department", "ManagerName", "Manager"},
		{"GitRow", "RepoDTO", []string{"Owner", "Remote"}, "DefaultBranch", "Branch", "LicenseName", "License"},
		{"ChargeRow", "ReceiptDTO", []string{"Note", "Ref"}, "CurrencyCode", "Currency", "ReceiptURL", "Receipt"},
		{"ContactRow", "ProfileDTO", []string{"City", "Note"}, "PhoneNumber", "Phone", "EmailAddr", "Email"},
		{"PostRow", "ArticleDTO", []string{"Slug", "Body"}, "Title", "Headline", "ShortSummary", "Summary"},
		{"JobRow", "BuildDTO", []string{"Runner", "Branch"}, "CommitSHA", "Commit", "BuildStatus", "Status"},
		{"VaultRow", "SecretDTO", []string{"Path", "Owner"}, "SecretKey", "Key", "KeyVersion", "Version"},
		{"LocaleRow", "LocaleDTO", []string{"Currency", "Country"}, "LanguageCode", "Language", "TimeZoneName", "Timezone"},
	}
	for _, s := range sliceSpecs {
		cs = append(cs, mkSliceAdaptCase(s.srcS, s.dstS, s.dist, s.s1, s.d1, s.s2, s.d2))
	}

	// 4. 15 multi-hop nested map indexing cases
	nestedSpecs := []struct {
		v, outS, midF, midS string
		outD, midD          []string
		want                string
	}{
		{"ordersByEmail", "Order", "Customer", "Contact", []string{"OrderID"}, []string{"Phone", "City"}, "PrimaryEmail"},
		{"ordersByPhone", "Order", "Customer", "Contact", []string{"OrderID"}, []string{"Email", "City"}, "PhoneNumber"},
		{"ordersByCity", "Order", "Billing", "Address", []string{"OrderID"}, []string{"Street", "Country"}, "CityName"},
		{"ordersByCountry", "Order", "Billing", "Address", []string{"OrderID"}, []string{"Street", "City"}, "CountryCode"},
		{"prsByLogin", "PR", "Author", "Account", []string{"Title"}, []string{"Bio", "Avatar"}, "Login"},
		{"prsByEmail", "PR", "Author", "Account", []string{"Title"}, []string{"Bio", "Avatar"}, "EmailAddress"},
		{"releasesByRegion", "Release", "Target", "Cluster", []string{"Tag"}, []string{"Owner", "Tier"}, "RegionName"},
		{"dispatchesByCity", "Dispatch", "Origin", "Warehouse", []string{"BatchID"}, []string{"Code", "Zone"}, "City"},
		{"dispatchesByCarrier", "Dispatch", "Transit", "Carrier", []string{"BatchID"}, []string{"Code", "Phone"}, "CompanyName"},
		{"bugsByEmail", "Bug", "Reporter", "Person", []string{"BugID"}, []string{"Role", "Team"}, "Email"},
		{"eventsByHostname", "Event", "Node", "Machine", []string{"EventID"}, []string{"Zone", "Kernel"}, "Hostname"},
		{"certsByDomain", "TLSInfo", "Subject", "Identity", []string{"Serial"}, []string{"Country", "Org"}, "DomainName"},
		{"loginsByIP", "Login", "Network", "Peer", []string{"SessionID"}, []string{"ASN", "Region"}, "IPAddress"},
		{"bookingsByEmail", "Reservation", "Guest", "Traveler", []string{"Code"}, []string{"Passport", "Tier"}, "EmailAddr"},
		{"enrollmentsByEmail", "Enrollment", "Teacher", "Faculty", []string{"Term"}, []string{"Office", "Dept"}, "Email"},
	}
	for _, n := range nestedSpecs {
		cs = append(cs, mkNestedIndex(n.v, n.outS, n.midF, n.midS, n.outD, n.midD, n.want))
	}

	return cs
}

// TestLiveIndexAndMap100 runs 100 distinct indexing & mapping cases against local Ollaya
// using the 2-tier batched hierarchy (coba:68m-ternary -> decider:0.8b).
// Run with: GOLLM_LIVE=1 go test -v -run TestLiveIndexAndMap100 ./transpile
func TestLiveIndexAndMap100(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live 100-case indexing & mapping benchmark")
	}

	ctx := context.Background()
	os.Setenv("GOLLM_HTTP_MODEL", "coba:68m-ternary")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	cases := buildIndexAndMap100()
	if len(cases) != 100 {
		t.Fatalf("expected 100 cases, got %d", len(cases))
	}

	// Tier 1: coba:68m-ternary across all 100 cases in one VRAM load,
	// carrying per-case lockfiles so Tier 2 only resolves the deferred fields.
	t1Start := time.Now()
	t1Pass, t1Wrong := 0, 0
	caseLocks := make([]*transpile.Lockfile, len(cases))
	var escalated []int
	for i, tc := range cases {
		lf := transpile.NewLockfile()
		caseLocks[i] = lf
		res, err := transpile.File(ctx, fmt.Sprintf("c%d.go", i+1), []byte(tc.src), transpile.Options{
			Model:         "coba:68m-ternary",
			Lockfile:      lf,
			MinConfidence: 0.55,
			MinMargin:     0.40,
		})
		if err != nil {
			escalated = append(escalated, i)
			continue
		}
		got := string(res.GoSource)
		ok := true
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				ok = false
				t.Logf("[T1-WRONG] #%d %s missing %q", i+1, tc.name, sub)
				break
			}
		}
		if ok {
			t1Pass++
		} else {
			t1Wrong++
		}
	}
	t1Dur := time.Since(t1Start)

	// Tier 2: single VRAM swap to coba:1b ONLY for escalated cases
	t2Pass, t2Wrong, t2Rej := 0, 0, 0
	var t2Dur time.Duration
	if len(escalated) > 0 {
		os.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
		_, _ = noul.Noul(ctx, "warmup", "warmup")
		t2Start := time.Now()
		for _, idx := range escalated {
			tc := cases[idx]
			res, err := transpile.File(ctx, fmt.Sprintf("c%d.go", idx+1), []byte(tc.src), transpile.Options{
				Model:         "coba:1b",
				Lockfile:      caseLocks[idx],
				MinConfidence: 0.55,
				MinMargin:     0.40,
			})
			if err != nil {
				t2Rej++
				t.Logf("[T2-REJECT] #%d %s: %v", idx+1, tc.name, strings.SplitN(err.Error(), "\n", 2)[0])
				continue
			}
			got := string(res.GoSource)
			ok := true
			for _, sub := range tc.wantSubs {
				if !strings.Contains(got, sub) {
					ok = false
					t.Logf("[T2-WRONG] #%d %s missing %q", idx+1, tc.name, sub)
					break
				}
			}
			if ok {
				t2Pass++
			} else {
				t2Wrong++
			}
		}
		t2Dur = time.Since(t2Start)
	}

	totPass := t1Pass + t2Pass
	totWrong := t1Wrong + t2Wrong
	prec := 100.0
	if totPass+totWrong > 0 {
		prec = float64(totPass) / float64(totPass+totWrong) * 100
	}
	t.Logf("TIER 1 (coba:68m-ternary): pass=%d/100 wrong=%d escalated=%d time=%v", t1Pass, t1Wrong, len(escalated), t1Dur.Round(time.Millisecond))
	t.Logf("TIER 2 (coba:1b):          rescued=%d wrong=%d rejected=%d time=%v", t2Pass, t2Wrong, t2Rej, t2Dur.Round(time.Millisecond))
	t.Logf("COMBINED INDEX+MAP 100:    passed=%d/100 (%.1f%%) wrong=%d precision=%.2f%% total_time=%v",
		totPass, float64(totPass), totWrong, prec, (t1Dur + t2Dur).Round(time.Millisecond))

	if totWrong > 0 {
		t.Fatalf("expected 0 wrong emissions, got %d", totWrong)
	}
	if totPass < 90 {
		t.Fatalf("expected >= 90/100 passed, got %d/100", totPass)
	}
}
