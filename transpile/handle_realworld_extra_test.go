package transpile_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type handleExtraCase struct {
	name             string
	repo             string
	source           string
	url              string
	evidenceLevel    string
	expectFailClosed bool
	src              string
	wantSubs         []string
	sentinelMap      map[string]string
}

func buildHandleRealWorldExtra() []handleExtraCase {
	return []handleExtraCase{
		// 8. nats-io/nats-server — server/errors.go:23 (doc_and_msg)
		{
			name: "NatsServerErrorsToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:23",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L23", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrConnectionClosed represents an error condition on a closed connection.
	ErrConnectionClosed = errors.New("connection closed")
	// ErrAuthentication represents an error condition on failed authentication.
	ErrAuthentication = errors.New("authentication error")
	// ErrAuthTimeout represents an error condition on failed authorization due to timeout.
	ErrAuthTimeout = errors.New("authentication timeout")
	// ErrAuthExpired represents an expired authorization due to timeout.
	ErrAuthExpired = errors.New("authentication expired")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrConnectionClosed, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrConnectionClosed):", "return http.StatusConflict", "case errors.Is(err, ErrAuthentication):", "return http.StatusInternalServerError", "case errors.Is(err, ErrAuthTimeout):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrAuthExpired):", "return http.StatusTooManyRequests"},
			sentinelMap: map[string]string{"ErrAuthExpired": "http.StatusTooManyRequests", "ErrAuthTimeout": "http.StatusTooManyRequests", "ErrAuthentication": "http.StatusInternalServerError"},
		},
		// 9. containers/podman — libpod/define/errors.go:13 (doc_and_msg)
		{
			name: "PodmanErrorsToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:13",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L13", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNoSuchCtr indicates the requested container does not exist
	ErrNoSuchCtr = errors.New("no such container")
	// ErrNoSuchPod indicates the requested pod does not exist
	ErrNoSuchPod = errors.New("no such pod")
	// ErrNoSuchVolume indicates the requested volume does not exist
	ErrNoSuchVolume = errors.New("no such volume")
	// ErrNoSuchExecSession indicates that the requested exec session does not exist.
	ErrNoSuchExecSession = errors.New("no such exec session")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoSuchCtr, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoSuchCtr):", "return http.StatusNotFound", "case errors.Is(err, ErrNoSuchPod):", "return http.StatusNotFound", "case errors.Is(err, ErrNoSuchVolume):", "return http.StatusNotFound", "case errors.Is(err, ErrNoSuchExecSession):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrNoSuchExecSession": "http.StatusNotFound", "ErrNoSuchPod": "http.StatusNotFound", "ErrNoSuchVolume": "http.StatusNotFound"},
		},
		// 10. IBM/sarama — errors.go:11 (doc_and_msg)
		{
			name: "SaramaErrorsToHTTPStatus", repo: "IBM/sarama", source: "errors.go:11",
			url: "https://github.com/IBM/sarama/blob/main/errors.go#L11", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package sarama

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrOutOfBrokers is the error returned when the client has run out of brokers to talk to because all of them errored or otherwise failed to respond.
	ErrOutOfBrokers = errors.New("kafka: client has run out of available brokers to talk to")
	// ErrBrokerNotFound is the error returned when there's no broker found for the requested ID.
	ErrBrokerNotFound = errors.New("kafka: broker for ID is not found")
	// ErrClosedClient is the error returned when a method is called on a client that has been closed.
	ErrClosedClient = errors.New("kafka: tried to use a client that was closed")
	// ErrIncompleteResponse is the error returned when the server returns a syntactically valid response, but it does not contain the expected information.
	ErrIncompleteResponse = errors.New("kafka: response did not contain all the expected topic/partition blocks")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrOutOfBrokers, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrOutOfBrokers):", "return http.StatusInternalServerError", "case errors.Is(err, ErrBrokerNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrClosedClient):", "return http.StatusConflict", "case errors.Is(err, ErrIncompleteResponse):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrBrokerNotFound": "http.StatusNotFound", "ErrClosedClient": "http.StatusConflict", "ErrIncompleteResponse": "http.StatusBadRequest"},
		},
		// 11. tikv/client-go — error/error.go:56 (doc_and_msg)
		{
			name: "ClientGoErrorToHTTPStatus", repo: "tikv/client-go", source: "error/error.go:56",
			url: "https://github.com/tikv/client-go/blob/master/error/error.go#L56", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package clientgo

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrBodyMissing response body is missing error
	ErrBodyMissing = errors.New("response body is missing")
	// ErrTiDBShuttingDown is returned when TiDB is closing and send request to tikv fail, do not retry.
	ErrTiDBShuttingDown = errors.New("tidb server shutting down")
	// ErrNotExist means the related data not exist.
	ErrNotExist = errors.New("not exist")
	// ErrCannotSetNilValue is the error when sets an empty value.
	ErrCannotSetNilValue = errors.New("can not set nil value")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrBodyMissing, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrBodyMissing):", "return http.StatusBadRequest", "case errors.Is(err, ErrTiDBShuttingDown):", "return http.StatusBadRequest", "case errors.Is(err, ErrNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrCannotSetNilValue):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrCannotSetNilValue": "http.StatusBadRequest", "ErrNotExist": "http.StatusNotFound", "ErrTiDBShuttingDown": "http.StatusBadRequest"},
		},
		// 12. pion/webrtc — errors.go:12 (doc_and_msg)
		{
			name: "WebrtcErrorsToHTTPStatus", repo: "pion/webrtc", source: "errors.go:12",
			url: "https://github.com/pion/webrtc/blob/main/errors.go#L12", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package webrtc

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrUnknownType indicates an error with Unknown info.
	ErrUnknownType = errors.New("unknown")
	// ErrConnectionClosed indicates an operation executed after connection has already been closed.
	ErrConnectionClosed = errors.New("connection closed")
	// ErrDataChannelNotOpen indicates an operation executed when the data channel is not (yet) open.
	ErrDataChannelNotOpen = errors.New("data channel not open")
	// ErrCertificateExpired indicates that an x509 certificate has expired.
	ErrCertificateExpired = errors.New("x509Cert expired")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrUnknownType, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrUnknownType):", "return http.StatusNotFound", "case errors.Is(err, ErrConnectionClosed):", "return http.StatusConflict", "case errors.Is(err, ErrDataChannelNotOpen):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCertificateExpired):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCertificateExpired": "http.StatusInternalServerError", "ErrConnectionClosed": "http.StatusConflict", "ErrDataChannelNotOpen": "http.StatusInternalServerError"},
		},
		// 13. dgraph-io/badger — errors.go:21 (doc_and_msg)
		{
			name: "BadgerErrorsToHTTPStatus", repo: "dgraph-io/badger", source: "errors.go:21",
			url: "https://github.com/dgraph-io/badger/blob/main/errors.go#L21", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package badger

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrValueLogSize is returned when opt.ValueLogFileSize option is not within the valid range.
	ErrValueLogSize = errors.New("Invalid ValueLogFileSize, must be in range [1MB, 2GB)")
	// ErrKeyNotFound is returned when key isn't found on a txn.Get.
	ErrKeyNotFound = errors.New("Key not found")
	// ErrTxnTooBig is returned if too many writes are fit into a single transaction.
	ErrTxnTooBig = errors.New("Txn is too big to fit into one request")
	// ErrConflict is returned when a transaction conflicts with another transaction. This can happen if the read rows had been updated concurrently by another transaction.
	ErrConflict = errors.New("Transaction Conflict. Please retry")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrValueLogSize, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrValueLogSize):", "return http.StatusBadRequest", "case errors.Is(err, ErrKeyNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrTxnTooBig):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrConflict):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrConflict": "http.StatusConflict", "ErrKeyNotFound": "http.StatusNotFound", "ErrTxnTooBig": "http.StatusTooManyRequests"},
		},
		// 14. go-gorm/gorm — errors.go:13 (doc_and_msg)
		{
			name: "GormErrorsToHTTPStatus", repo: "go-gorm/gorm", source: "errors.go:13",
			url: "https://github.com/go-gorm/gorm/blob/master/errors.go#L13", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src:         "package gorm\n\nimport (\n\t\"errors\"\n\t\"net/http\"\n\t\"gollm/decide\"\n)\n\nvar (\n\t// ErrInvalidTransaction invalid transaction when you are trying to `Commit` or `Rollback`\n\tErrInvalidTransaction = errors.New(\"invalid transaction\")\n\t// ErrNotImplemented not implemented\n\tErrNotImplemented = errors.New(\"not implemented\")\n\t// ErrMissingWhereClause missing where clause\n\tErrMissingWhereClause = errors.New(\"WHERE conditions required\")\n\t// ErrUnsupportedRelation unsupported relations\n\tErrUnsupportedRelation = errors.New(\"unsupported relations\")\n)\n\nfunc HTTPStatus(err error) int {\n\treturn decide.Error[int](err,\n\t\tdecide.When(ErrInvalidTransaction, http.StatusBadRequest),\n\t)\n}",
			wantSubs:    []string{"case errors.Is(err, ErrInvalidTransaction):", "return http.StatusBadRequest", "case errors.Is(err, ErrNotImplemented):", "return http.StatusInternalServerError", "case errors.Is(err, ErrMissingWhereClause):", "return http.StatusBadRequest", "case errors.Is(err, ErrUnsupportedRelation):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrMissingWhereClause": "http.StatusBadRequest", "ErrNotImplemented": "http.StatusInternalServerError", "ErrUnsupportedRelation": "http.StatusInternalServerError"},
		},
		// 15. boltdb/bolt — errors.go:9 (doc_and_msg)
		{
			name: "BoltErrorsToHTTPStatus", repo: "boltdb/bolt", source: "errors.go:9",
			url: "https://github.com/boltdb/bolt/blob/master/errors.go#L9", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package bolt

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrDatabaseNotOpen is returned when a DB instance is accessed before it is opened or after it is closed.
	ErrDatabaseNotOpen = errors.New("database not open")
	// ErrDatabaseOpen is returned when opening a database that is already open.
	ErrDatabaseOpen = errors.New("database already open")
	// ErrInvalid is returned when both meta pages on a database are invalid. This typically occurs when a file is not a bolt database.
	ErrInvalid = errors.New("invalid database")
	// ErrVersionMismatch is returned when the data file was created with a different version of Bolt.
	ErrVersionMismatch = errors.New("version mismatch")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrDatabaseNotOpen, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrDatabaseNotOpen):", "return http.StatusConflict", "case errors.Is(err, ErrDatabaseOpen):", "return http.StatusConflict", "case errors.Is(err, ErrInvalid):", "return http.StatusInternalServerError", "case errors.Is(err, ErrVersionMismatch):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrDatabaseOpen": "http.StatusConflict", "ErrInvalid": "http.StatusInternalServerError", "ErrVersionMismatch": "http.StatusConflict"},
		},
		// 16. owncloud/ocis — services/webdav/pkg/errors/error.go:117 (doc_and_msg)
		{
			name: "OcisErrorToHTTPStatus", repo: "owncloud/ocis", source: "services/webdav/pkg/errors/error.go:117",
			url: "https://github.com/owncloud/ocis/blob/master/services/webdav/pkg/errors/error.go#L117", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package ocis

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrInvalidDepth is an invalid depth header error
	ErrInvalidDepth = errors.New("webdav: invalid depth")
	// ErrInvalidPropfind is an invalid propfind error
	ErrInvalidPropfind = errors.New("webdav: invalid propfind")
	// ErrInvalidProppatch is an invalid proppatch error
	ErrInvalidProppatch = errors.New("webdav: invalid proppatch")
	// ErrInvalidLockInfo is an invalid lock error
	ErrInvalidLockInfo = errors.New("webdav: invalid lock info")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidDepth, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidDepth):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidPropfind):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidProppatch):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidLockInfo):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalidLockInfo": "http.StatusBadRequest", "ErrInvalidPropfind": "http.StatusBadRequest", "ErrInvalidProppatch": "http.StatusBadRequest"},
		},
		// 17. openbao/openbao — sdk/logical/error.go:17 (doc_and_msg)
		{
			name: "OpenbaoErrorToHTTPStatus", repo: "openbao/openbao", source: "sdk/logical/error.go:17",
			url: "https://github.com/openbao/openbao/blob/main/sdk/logical/error.go#L17", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package openbao

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrUnsupportedOperation is returned if the operation is not supported by the logical backend.
	ErrUnsupportedOperation = errors.New("unsupported operation")
	// ErrUnsupportedPath is returned if the path is not supported by the logical backend.
	ErrUnsupportedPath = errors.New("unsupported path")
	// ErrLockedNamespace is returned if the namespace (path) is locked and cannot be accessed without unlocking.
	ErrLockedNamespace = errors.New("locked namespace")
	// ErrInvalidRequest is returned if the request is invalid
	ErrInvalidRequest = errors.New("invalid request")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrUnsupportedOperation, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrUnsupportedOperation):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnsupportedPath):", "return http.StatusNotFound", "case errors.Is(err, ErrLockedNamespace):", "return http.StatusConflict", "case errors.Is(err, ErrInvalidRequest):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalidRequest": "http.StatusBadRequest", "ErrLockedNamespace": "http.StatusConflict", "ErrUnsupportedPath": "http.StatusNotFound"},
		},
		// 18. tidwall/buntdb — buntdb.go:30 (doc_and_msg)
		{
			name: "BuntdbBuntdbToHTTPStatus", repo: "tidwall/buntdb", source: "buntdb.go:30",
			url: "https://github.com/tidwall/buntdb/blob/master/buntdb.go#L30", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package buntdb

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrTxNotWritable is returned when performing a write operation on a read-only transaction.
	ErrTxNotWritable = errors.New("tx not writable")
	// ErrTxClosed is returned when committing or rolling back a transaction that has already been committed or rolled back.
	ErrTxClosed = errors.New("tx closed")
	// ErrNotFound is returned when an item or index is not in the database.
	ErrNotFound = errors.New("not found")
	// ErrInvalid is returned when the database file is an invalid format.
	ErrInvalid = errors.New("invalid database")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrTxNotWritable, http.StatusForbidden),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrTxNotWritable):", "return http.StatusForbidden", "case errors.Is(err, ErrTxClosed):", "return http.StatusConflict", "case errors.Is(err, ErrNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrInvalid):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrInvalid": "http.StatusInternalServerError", "ErrNotFound": "http.StatusNotFound", "ErrTxClosed": "http.StatusConflict"},
		},
		// 19. mudler/LocalAI — core/services/modeladmin/errors.go:9 (doc_and_msg)
		{
			name: "LocalAIErrorsToHTTPStatus", repo: "mudler/LocalAI", source: "core/services/modeladmin/errors.go:9",
			url: "https://github.com/mudler/LocalAI/blob/master/core/services/modeladmin/errors.go#L9", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package localai

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNameRequired is returned when an operation needs a model name and got nothing.
	ErrNameRequired = errors.New("model name is required")
	// ErrNotFound is returned when the model name doesn't exist in the loader.
	ErrNotFound = errors.New("model configuration not found")
	// ErrConfigFileMissing is returned when the loader knows the model but its config file is unset (in-memory-only model — shouldn't happen on disk).
	ErrConfigFileMissing = errors.New("model configuration file not found")
	// ErrPathNotTrusted is returned when utils.VerifyPath rejects a config path.
	ErrPathNotTrusted = errors.New("model configuration path not trusted")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNameRequired, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNameRequired):", "return http.StatusBadRequest", "case errors.Is(err, ErrNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrConfigFileMissing):", "return http.StatusNotFound", "case errors.Is(err, ErrPathNotTrusted):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrConfigFileMissing": "http.StatusNotFound", "ErrNotFound": "http.StatusNotFound", "ErrPathNotTrusted": "http.StatusBadRequest"},
		},
		// 20. go-jose/go-jose — shared.go:49 (doc_and_msg)
		{
			name: "GoJoseSharedToHTTPStatus", repo: "go-jose/go-jose", source: "shared.go:49",
			url: "https://github.com/go-jose/go-jose/blob/main/shared.go#L49", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package gojose

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrCryptoFailure represents an error in cryptographic primitive. This occurs when, for example, a message had an invalid authentication tag or could not be decrypted.
	ErrCryptoFailure = errors.New("go-jose/go-jose: error in cryptographic primitive")
	// ErrUnsupportedAlgorithm indicates that a selected algorithm is not supported. This occurs when trying to instantiate an encrypter for an algorithm that is not yet implemented.
	ErrUnsupportedAlgorithm = errors.New("go-jose/go-jose: unknown/unsupported algorithm")
	// ErrUnsupportedKeyType indicates that the given key is not supported.
	ErrUnsupportedKeyType = errors.New("go-jose/go-jose: unsupported key type, format, curve, or RSA modulus size")
	// ErrInvalidKeySize indicates that the given key is not the correct size for the selected algorithm. This can occur, for example, when trying to encrypt with AES-256 but passing only a 128-bit key as input.
	ErrInvalidKeySize = errors.New("go-jose/go-jose: invalid key size for algorithm")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCryptoFailure, http.StatusUnauthorized),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCryptoFailure):", "return http.StatusUnauthorized", "case errors.Is(err, ErrUnsupportedAlgorithm):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnsupportedKeyType):", "return http.StatusInternalServerError", "case errors.Is(err, ErrInvalidKeySize):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalidKeySize": "http.StatusBadRequest", "ErrUnsupportedAlgorithm": "http.StatusInternalServerError", "ErrUnsupportedKeyType": "http.StatusInternalServerError"},
		},
		// 21. gofiber/fiber — error.go:16 (doc_and_msg)
		{
			name: "FiberErrorToHTTPStatus", repo: "gofiber/fiber", source: "error.go:16",
			url: "https://github.com/gofiber/fiber/blob/main/error.go#L16", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package fiber

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrGracefulTimeout is returned when shutdown: graceful timeout has been reached, exiting.
	ErrGracefulTimeout = errors.New("shutdown: graceful timeout has been reached, exiting")
	// ErrNotRunning indicates that a Shutdown method was called on an App without a server, one that New did not create. An app that does not serve yet is no error: see App.Shutdown.
	ErrNotRunning = errors.New("shutdown: server is not running")
	// ErrHandlerExited is returned by App.Test, and reported by fibertest.Benchmark, if a handler calls runtime.Goexit(), as t.Fatal or b.Fatal in a handler does.
	ErrHandlerExited = errors.New("runtime.Goexit() called in handler or server panic")
	// ErrNoViewEngineConfigured indicates that a helper requiring a view engine was invoked without one configured.
	ErrNoViewEngineConfigured = errors.New("fiber: no view engine configured")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrGracefulTimeout, http.StatusTooManyRequests),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrGracefulTimeout):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrNotRunning):", "return http.StatusInternalServerError", "case errors.Is(err, ErrHandlerExited):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoViewEngineConfigured):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrHandlerExited": "http.StatusInternalServerError", "ErrNoViewEngineConfigured": "http.StatusInternalServerError", "ErrNotRunning": "http.StatusInternalServerError"},
		},
		// 22. jaegertracing/jaeger — internal/storage/v2/api/tracestore/errors.go:23 (doc_and_msg)
		{
			name: "JaegerErrorsToHTTPStatus", repo: "jaegertracing/jaeger", source: "internal/storage/v2/api/tracestore/errors.go:23",
			url: "https://github.com/jaegertracing/jaeger/blob/main/internal/storage/v2/api/tracestore/errors.go#L23", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package jaeger

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrInvalidQuery is the root of every refusal of a query that is malformed on its own terms.
	ErrInvalidQuery = errors.New("invalid query")
	// ErrFilterInvalid is returned for a query filter whose value does not fit the field it compares — the kind of mistake a structural check cannot catch, because the filter AST deliberately does not carry types (RFC 0005 §6.1).
	ErrFilterInvalid = errors.New("invalid query filter")
	// ErrFilterUnsupported is returned for a well-formed query filter that the storage cannot serve — a level it does not index, an operator it has not implemented, or a boolean structure a flat index cannot evaluate (RFC 0005 §7). The query is refused rather than approximated, so a caller never reads a narrower answer as the whole one. The query service returns it for the limits a Reader declared through FilterCapabilities, and a Reader returns it for the ones that declaration is too coarse to express — a built-in field of a level it serves but does not store, or an operator it serves on some references and not others.
	ErrFilterUnsupported = errors.New("this storage backend cannot serve this query filter")
	// ErrSpanOrderInvalid is returned for an ordering that is malformed on its own terms, independent of any backend (RFC 0016 §6.3).
	ErrSpanOrderInvalid = errors.New("invalid span ordering")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidQuery, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidQuery):", "return http.StatusBadRequest", "case errors.Is(err, ErrFilterInvalid):", "return http.StatusBadRequest", "case errors.Is(err, ErrFilterUnsupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrSpanOrderInvalid):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrFilterInvalid": "http.StatusBadRequest", "ErrFilterUnsupported": "http.StatusInternalServerError", "ErrSpanOrderInvalid": "http.StatusBadRequest"},
		},
		// 23. oklog/ulid — ulid.go:53 (doc_and_msg)
		{
			name: "UlidUlidToHTTPStatus", repo: "oklog/ulid", source: "ulid.go:53",
			url: "https://github.com/oklog/ulid/blob/main/ulid.go#L53", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package ulid

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrDataSize is returned when parsing or unmarshaling ULIDs with the wrong data size.
	ErrDataSize = errors.New("ulid: bad data size when unmarshaling")
	// ErrInvalidCharacters is returned when parsing or unmarshaling ULIDs with invalid Base32 encodings.
	ErrInvalidCharacters = errors.New("ulid: bad data characters when unmarshaling")
	// ErrBufferSize is returned when marshalling ULIDs to a buffer of insufficient size.
	ErrBufferSize = errors.New("ulid: bad buffer size when marshaling")
	// ErrBigTime is returned when constructing a ULID with a time that is larger than MaxTime.
	ErrBigTime = errors.New("ulid: time too big")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrDataSize, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrDataSize):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidCharacters):", "return http.StatusBadRequest", "case errors.Is(err, ErrBufferSize):", "return http.StatusBadRequest", "case errors.Is(err, ErrBigTime):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrBigTime": "http.StatusInternalServerError", "ErrBufferSize": "http.StatusBadRequest", "ErrInvalidCharacters": "http.StatusBadRequest"},
		},
		// 24. dapr/dapr — pkg/actors/errors/errors.go:26 (doc_and_msg)
		{
			name: "DaprErrorsToHTTPStatus", repo: "dapr/dapr", source: "pkg/actors/errors/errors.go:26",
			url: "https://github.com/dapr/dapr/blob/master/pkg/actors/errors/errors.go#L26", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package dapr

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrReminderCanceled is returned when the reminder has been canceled.
	ErrReminderCanceled = errors.New("reminder has been canceled")
	// ErrTimerFireNotLocal is returned when a timer fire is dropped because the actor is no longer hosted on this instance.
	ErrTimerFireNotLocal = errors.New("timer fire dropped: actor is no longer hosted on this instance")
	// ErrTimerFireStale is returned when a timer fire is dropped because the timer was deleted or replaced while the fire waited to run.
	ErrTimerFireStale = errors.New("timer fire dropped: timer was removed")
	// ErrCreatingActor is returned when the table cannot create an actor because its not registered.
	ErrCreatingActor = errors.New("failed to create actor")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrReminderCanceled, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrReminderCanceled):", "return http.StatusInternalServerError", "case errors.Is(err, ErrTimerFireNotLocal):", "return http.StatusInternalServerError", "case errors.Is(err, ErrTimerFireStale):", "return http.StatusConflict", "case errors.Is(err, ErrCreatingActor):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCreatingActor": "http.StatusInternalServerError", "ErrTimerFireNotLocal": "http.StatusInternalServerError", "ErrTimerFireStale": "http.StatusConflict"},
		},
		// 25. siderolabs/talos — internal/pkg/md/errors.go:21 (doc_and_msg)
		{
			name: "TalosErrorsToHTTPStatus", repo: "siderolabs/talos", source: "internal/pkg/md/errors.go:21",
			url: "https://github.com/siderolabs/talos/blob/main/internal/pkg/md/errors.go#L21", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package talos

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNotFound is returned when the target array or member device does not exist.
	ErrNotFound = errors.New("md: array not found")
	// ErrInUse is returned when the array or a member device is busy (mounted, held open, or claimed by another device).
	ErrInUse = errors.New("md: resource in use")
	// ErrExists is returned when a create operation targets a device that is already part of a RAID array, or an array name that already exists.
	ErrExists = errors.New("md: array or member already exists")
	// ErrInvalidArgument is returned when mdadm rejected the command line (bad flags, wrong device count for the level, ...).
	ErrInvalidArgument = errors.New("md: invalid argument")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrInUse):", "return http.StatusConflict", "case errors.Is(err, ErrExists):", "return http.StatusConflict", "case errors.Is(err, ErrInvalidArgument):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrExists": "http.StatusConflict", "ErrInUse": "http.StatusConflict", "ErrInvalidArgument": "http.StatusBadRequest"},
		},
		// 26. temporalio/sdk-go — internal/error.go:394 (doc_and_msg)
		{
			name: "SdkGoErrorToHTTPStatus", repo: "temporalio/sdk-go", source: "internal/error.go:394",
			url: "https://github.com/temporalio/sdk-go/blob/main/internal/error.go#L394", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package sdkgo

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNoData is returned when trying to extract strong typed data while there is no data available.  Exposed as: [go.temporal.io/sdk/temporal.ErrNoData]
	ErrNoData = errors.New("no data available")
	// ErrTooManyArg is returned when trying to extract strong typed data with more arguments than available data.
	ErrTooManyArg = errors.New("too many arguments")
	// ErrActivityResultPending is returned from activity's implementation to indicate the activity is not completed when activity method returns. Activity needs to be completed by Client.CompleteActivity() separately. For example, if an activity require human interaction (like approve an expense report), the activity could return activity.ErrResultPending which indicate the activity is not done yet. Then, when the waited human action happened, it needs to trigger something that could report the activity completed event to temporal server via Client.CompleteActivity() API.  Exposed as: [go.temporal.io/sdk/activity.ErrResultPending]
	ErrActivityResultPending = errors.New("not error: do not autocomplete, using Client.CompleteActivity() to complete")
	// ErrScheduleAlreadyRunning is returned if there's already a running (not deleted) Schedule with the same ID  Exposed as: [go.temporal.io/sdk/temporal.ErrScheduleAlreadyRunning]
	ErrScheduleAlreadyRunning = errors.New("schedule with this ID is already registered")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoData, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoData):", "return http.StatusBadRequest", "case errors.Is(err, ErrTooManyArg):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrActivityResultPending):", "return http.StatusInternalServerError", "case errors.Is(err, ErrScheduleAlreadyRunning):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrActivityResultPending": "http.StatusInternalServerError", "ErrScheduleAlreadyRunning": "http.StatusConflict", "ErrTooManyArg": "http.StatusTooManyRequests"},
		},
		// 27. coredns/coredns — plugin/pkg/proxy/errors.go:10 (doc_and_msg)
		{
			name: "CorednsErrorsToHTTPStatus", repo: "coredns/coredns", source: "plugin/pkg/proxy/errors.go:10",
			url: "https://github.com/coredns/coredns/blob/master/plugin/pkg/proxy/errors.go#L10", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package coredns

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNoHealthy means no healthy proxies left.
	ErrNoHealthy = errors.New("no healthy proxies")
	// ErrNoForward means no forwarder defined.
	ErrNoForward = errors.New("no forwarder defined")
	// ErrCachedClosed means cached connection was closed by peer.
	ErrCachedClosed = errors.New("cached connection was closed by peer")
	// ErrUnsupportedRequest means the proxy transport cannot represent the request.
	ErrUnsupportedRequest = errors.New("proxy: unsupported request")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoHealthy, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoHealthy):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoForward):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCachedClosed):", "return http.StatusConflict", "case errors.Is(err, ErrUnsupportedRequest):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCachedClosed": "http.StatusConflict", "ErrNoForward": "http.StatusInternalServerError", "ErrUnsupportedRequest": "http.StatusInternalServerError"},
		},
		// 28. distribution/distribution — errors.go:13 (doc_and_msg)
		{
			name: "DistributionErrorsToHTTPStatus", repo: "distribution/distribution", source: "errors.go:13",
			url: "https://github.com/distribution/distribution/blob/main/errors.go#L13", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package distribution

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrAccessDenied is returned when an access to a requested resource is denied.
	ErrAccessDenied = errors.New("access denied")
	// ErrManifestNotModified is returned when a conditional manifest GetByTag returns nil due to the client indicating it has the latest version
	ErrManifestNotModified = errors.New("manifest not modified")
	// ErrUnsupported is returned when an unimplemented or unsupported action is performed
	ErrUnsupported = errors.New("operation unsupported")
	// ErrSchemaV1Unsupported is returned when a client tries to upload a schema v1 manifest but the registry is configured to reject it
	ErrSchemaV1Unsupported = errors.New("manifest schema v1 unsupported")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrAccessDenied, http.StatusForbidden),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrAccessDenied):", "return http.StatusForbidden", "case errors.Is(err, ErrManifestNotModified):", "return http.StatusBadRequest", "case errors.Is(err, ErrUnsupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrSchemaV1Unsupported):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrManifestNotModified": "http.StatusBadRequest", "ErrSchemaV1Unsupported": "http.StatusInternalServerError", "ErrUnsupported": "http.StatusInternalServerError"},
		},
		// 29. helm/helm — pkg/storage/driver/driver.go:29 (doc_and_msg)
		{
			name: "HelmDriverToHTTPStatus", repo: "helm/helm", source: "pkg/storage/driver/driver.go:29",
			url: "https://github.com/helm/helm/blob/main/pkg/storage/driver/driver.go#L29", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package helm

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrReleaseNotFound indicates that a release is not found.
	ErrReleaseNotFound = errors.New("release: not found")
	// ErrReleaseExists indicates that a release already exists.
	ErrReleaseExists = errors.New("release: already exists")
	// ErrInvalidKey indicates that a release key could not be parsed.
	ErrInvalidKey = errors.New("release: invalid key")
	// ErrNoDeployedReleases indicates that there are no releases with the given key in the deployed state
	ErrNoDeployedReleases = errors.New("has no deployed releases")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrReleaseNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrReleaseNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrReleaseExists):", "return http.StatusConflict", "case errors.Is(err, ErrInvalidKey):", "return http.StatusBadRequest", "case errors.Is(err, ErrNoDeployedReleases):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrInvalidKey": "http.StatusBadRequest", "ErrNoDeployedReleases": "http.StatusInternalServerError", "ErrReleaseExists": "http.StatusConflict"},
		},
		// 30. tektoncd/pipeline — pkg/trustedresources/errors.go:22 (doc_and_msg)
		{
			name: "PipelineErrorsToHTTPStatus", repo: "tektoncd/pipeline", source: "pkg/trustedresources/errors.go:22",
			url: "https://github.com/tektoncd/pipeline/blob/main/pkg/trustedresources/errors.go#L22", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package pipeline

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrResourceVerificationFailed is returned when trusted resources fails verification.
	ErrResourceVerificationFailed = errors.New("resource verification failed")
	// ErrNoMatchedPolicies is returned when no policies are matched
	ErrNoMatchedPolicies = errors.New("no policies are matched")
	// ErrRegexMatch is returned when regex match returns error
	ErrRegexMatch = errors.New("regex failed to match")
	// ErrResourceNotSupported is returned when the resource type is not supported
	ErrResourceNotSupported = errors.New("resource type not supported")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrResourceVerificationFailed, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrResourceVerificationFailed):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoMatchedPolicies):", "return http.StatusInternalServerError", "case errors.Is(err, ErrRegexMatch):", "return http.StatusInternalServerError", "case errors.Is(err, ErrResourceNotSupported):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrNoMatchedPolicies": "http.StatusInternalServerError", "ErrRegexMatch": "http.StatusInternalServerError", "ErrResourceNotSupported": "http.StatusInternalServerError"},
		},
		// 31. usememos/memos — provider/ai/errors.go:7 (doc_and_msg)
		{
			name: "MemosErrorsToHTTPStatus", repo: "usememos/memos", source: "provider/ai/errors.go:7",
			url: "https://github.com/usememos/memos/blob/main/provider/ai/errors.go#L7", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package memos

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrProviderNotFound indicates that a requested provider ID does not exist.
	ErrProviderNotFound = errors.New("AI provider not found")
	// ErrCapabilityUnsupported indicates that the provider does not support the requested capability.
	ErrCapabilityUnsupported = errors.New("AI provider capability unsupported")
	// ErrSTTNotSupported indicates that the provider does not have a dedicated speech-to-text endpoint. Use the audiollm package for multimodal audio understanding when this is returned.
	ErrSTTNotSupported = errors.New("provider does not support speech-to-text capability")
	// ErrAudioLLMNotSupported indicates that the provider does not have a multimodal-audio LLM available in this codebase.
	ErrAudioLLMNotSupported = errors.New("provider does not support multimodal audio capability")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrProviderNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrProviderNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrCapabilityUnsupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrSTTNotSupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrAudioLLMNotSupported):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrAudioLLMNotSupported": "http.StatusInternalServerError", "ErrCapabilityUnsupported": "http.StatusInternalServerError", "ErrSTTNotSupported": "http.StatusInternalServerError"},
		},
		// 32. weaviate/weaviate — cluster/types/errs.go:23 (doc_and_msg)
		{
			name: "WeaviateErrsToHTTPStatus", repo: "weaviate/weaviate", source: "cluster/types/errs.go:23",
			url: "https://github.com/weaviate/weaviate/blob/main/cluster/types/errs.go#L23", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package weaviate

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNotLeader is returned when an operation can't be completed on a follower or candidate node.
	ErrNotLeader = errors.New("node is not the leader")
	// ErrLeaderNotFound is returned when leader not found.
	ErrLeaderNotFound = errors.New("leader not found")
	// ErrNotOpen is returned when store not open.
	ErrNotOpen = errors.New("store not open")
	// ErrUnknownCommand is returned when unknown command.
	ErrUnknownCommand = errors.New("unknown command")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotLeader, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNotLeader):", "return http.StatusInternalServerError", "case errors.Is(err, ErrLeaderNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrNotOpen):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnknownCommand):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrLeaderNotFound": "http.StatusNotFound", "ErrNotOpen": "http.StatusInternalServerError", "ErrUnknownCommand": "http.StatusNotFound"},
		},
		// 33. cenkalti/backoff — error.go:12 (doc_and_msg)
		{
			name: "BackoffErrorToHTTPStatus", repo: "cenkalti/backoff", source: "error.go:12",
			url: "https://github.com/cenkalti/backoff/blob/v7/error.go#L12", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package backoff

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrPermanent is the cause when the operation returned a [Permanent] error.
	ErrPermanent = errors.New("backoff: permanent error")
	// ErrExhausted is the cause when retrying stops because [WithMaxTries] was reached or the backoff policy returned [Stop].
	ErrExhausted = errors.New("backoff: retries exhausted")
	// ErrMaxElapsedTime is the cause when retrying stops because [WithMaxElapsedTime] was reached.
	ErrMaxElapsedTime = errors.New("backoff: maximum elapsed time exceeded")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrPermanent, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrPermanent):", "return http.StatusInternalServerError", "case errors.Is(err, ErrExhausted):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrMaxElapsedTime):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrExhausted": "http.StatusTooManyRequests", "ErrMaxElapsedTime": "http.StatusInternalServerError"},
		},
		// 34. cilium/cilium — pkg/loadbalancer/errors.go:11 (doc_and_msg)
		{
			name: "CiliumErrorsToHTTPStatus", repo: "cilium/cilium", source: "pkg/loadbalancer/errors.go:11",
			url: "https://github.com/cilium/cilium/blob/main/pkg/loadbalancer/errors.go#L11", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package cilium

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrServiceNotFound occurs when a frontend is being upserted that refers to a non-existing service.
	ErrServiceNotFound = errors.New("service not found")
	// ErrFrontendConflict occurs when a frontend is being upserted but it already exists and is owned by a different service.
	ErrFrontendConflict = errors.New("frontend already owned by another service")
	// ErrInvalidL4Addr occurs when L4AddrFromString attempts to parse a malformed L4Addr string
	ErrInvalidL4Addr = errors.New("invalid l4 addr format. expected <proto>/<port>")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrServiceNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrServiceNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrFrontendConflict):", "return http.StatusConflict", "case errors.Is(err, ErrInvalidL4Addr):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrFrontendConflict": "http.StatusConflict", "ErrInvalidL4Addr": "http.StatusBadRequest"},
		},
		// 35. concourse/concourse — worker/runtime/errors.go:25 (doc_and_msg)
		{
			name: "ConcourseErrorsToHTTPStatus", repo: "concourse/concourse", source: "worker/runtime/errors.go:25",
			url: "https://github.com/concourse/concourse/blob/master/worker/runtime/errors.go#L25", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package concourse

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrGracePeriodTimeout indicates that the grace period for a graceful termination has been reached.
	ErrGracePeriodTimeout = errors.New("grace period timeout")
	// ErrNotImplemented indicates that a method is not implemented.
	ErrNotImplemented = errors.New("not implemented")
	// ErrGettingContainerIP indicates that there was an error reading the host file in the container
	ErrGettingContainerIP = errors.New("error getting container IP")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrGracePeriodTimeout, http.StatusTooManyRequests),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrGracePeriodTimeout):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrNotImplemented):", "return http.StatusInternalServerError", "case errors.Is(err, ErrGettingContainerIP):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrGettingContainerIP": "http.StatusInternalServerError", "ErrNotImplemented": "http.StatusInternalServerError"},
		},
		// 36. google/go-github — github/github.go:166 (doc_and_msg)
		{
			name: "GoGithubGithubToHTTPStatus", repo: "google/go-github", source: "github/github.go:166",
			url: "https://github.com/google/go-github/blob/master/github/github.go#L166", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package gogithub

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrPathForbidden is returned when a URL path contains ".." as a path segment, which could allow path traversal attacks.
	ErrPathForbidden = errors.New("path must not contain '..' due to auth vulnerability issue")
	// ErrUntrustedDestination is returned by [Client.NewUploadRequest] and [Client.NewFormRequest] when a request they build would send its body to an origin this client was not configured for.  The URL for such a request is routinely read out of an API response — a release's UploadURL is the usual case — so the host in one is chosen by whoever answered the request rather than by the caller. A response naming a foreign host must not be able to take the caller's bytes, and an error is the only safe answer: sending the payload unauthenticated, the way a credential is withheld, would report success for a request that never reached GitHub.  Configure the destination with [WithURLs] or [WithEnterpriseURLs] if a request legitimately belongs on a host other than BaseURL or UploadURL.
	ErrUntrustedDestination = errors.New("refusing to send a request body to a destination the client is not configured for")
	// ErrUnsupportedAPIVersion is returned when the API version specified in the request is not supported by the client.
	ErrUnsupportedAPIVersion = errors.New("unsupported api version")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrPathForbidden, http.StatusForbidden),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrPathForbidden):", "return http.StatusForbidden", "case errors.Is(err, ErrUntrustedDestination):", "return http.StatusUnauthorized", "case errors.Is(err, ErrUnsupportedAPIVersion):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrUnsupportedAPIVersion": "http.StatusInternalServerError", "ErrUntrustedDestination": "http.StatusUnauthorized"},
		},
		// 37. goreleaser/goreleaser — internal/pipe/git/errors.go:28 (doc_and_msg)
		{
			name: "GoreleaserErrorsToHTTPStatus", repo: "goreleaser/goreleaser", source: "internal/pipe/git/errors.go:28",
			url: "https://github.com/goreleaser/goreleaser/blob/main/internal/pipe/git/errors.go#L28", evidenceLevel: "doc_and_msg", expectFailClosed: false,
			src: `package goreleaser

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrNoTag happens if the underlying git repository doesn't contain any tags but no snapshot-release was requested.
	ErrNoTag = errors.New("git doesn't contain any tags - either add a tag or use --snapshot")
	// ErrNotRepository happens if you try to run goreleaser against a folder which is not a git repository.
	ErrNotRepository = errors.New("current folder is not a git repository")
	// ErrNoGit happens when git is not present in PATH.
	ErrNoGit = errors.New("git not present in PATH")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoTag, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoTag):", "return http.StatusBadRequest", "case errors.Is(err, ErrNotRepository):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoGit):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrNoGit": "http.StatusBadRequest", "ErrNotRepository": "http.StatusInternalServerError"},
		},
		// 38. gorilla/mux — mux.go:20 (doc_only)
		{
			name: "MuxMuxToHTTPStatus", repo: "gorilla/mux", source: "mux.go:20",
			url: "https://github.com/gorilla/mux/blob/main/mux.go#L20", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package mux

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrMethodMismatch is returned when the method in the request does not match the method defined against the route.
	ErrMethodMismatch = sentinel(1)
	// ErrNotFound is returned when no route match is found.
	ErrNotFound = sentinel(2)
	// ErrMetadataKeyNotFound is returned when the specified metadata key is not present in the map
	ErrMetadataKeyNotFound = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrMethodMismatch, http.StatusForbidden),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrMethodMismatch):", "return http.StatusForbidden", "case errors.Is(err, ErrNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrMetadataKeyNotFound):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrMetadataKeyNotFound": "http.StatusNotFound", "ErrNotFound": "http.StatusNotFound"},
		},
		// 39. grafana/grafana — pkg/plugins/errors.go:15 (doc_only)
		{
			name: "GrafanaErrorsToHTTPStatus", repo: "grafana/grafana", source: "pkg/plugins/errors.go:15",
			url: "https://github.com/grafana/grafana/blob/main/pkg/plugins/errors.go#L15", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package grafana

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrPluginNotRegistered error returned when a plugin is not registered.
	ErrPluginNotRegistered = sentinel(1)
	// ErrPluginUnavailable error returned when a plugin is unavailable.
	ErrPluginUnavailable = sentinel(2)
	// ErrMethodNotImplemented error returned when a plugin method is not implemented.
	ErrMethodNotImplemented = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrPluginNotRegistered, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrPluginNotRegistered):", "return http.StatusInternalServerError", "case errors.Is(err, ErrPluginUnavailable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrMethodNotImplemented):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrMethodNotImplemented": "http.StatusInternalServerError", "ErrPluginUnavailable": "http.StatusInternalServerError"},
		},
		// 40. hashicorp/vault — audit/errors.go:11 (doc_only)
		{
			name: "VaultErrorsToHTTPStatus", repo: "hashicorp/vault", source: "audit/errors.go:11",
			url: "https://github.com/hashicorp/vault/blob/main/audit/errors.go#L11", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package vault

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrInternal should be used to represent an unexpected error that occurred within the audit system.
	ErrInternal = sentinel(1)
	// ErrInvalidParameter should be used to represent an error in which the internal audit system is receiving invalid parameters from other parts of Vault which should have already been validated.
	ErrInvalidParameter = sentinel(2)
	// ErrExternalOptions should be used to represent an error related to invalid configuration provided to Vault (i.e. by the Vault Operator).
	ErrExternalOptions = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInternal, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInternal):", "return http.StatusInternalServerError", "case errors.Is(err, ErrInvalidParameter):", "return http.StatusInternalServerError", "case errors.Is(err, ErrExternalOptions):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrExternalOptions": "http.StatusBadRequest", "ErrInvalidParameter": "http.StatusInternalServerError"},
		},
		// 41. hibiken/asynq — internal/errors/errors.go:170 (doc_only)
		{
			name: "AsynqErrorsToHTTPStatus", repo: "hibiken/asynq", source: "internal/errors/errors.go:170",
			url: "https://github.com/hibiken/asynq/blob/master/internal/errors/errors.go#L170", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package asynq

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrNoProcessableTask indicates that there are no tasks ready to be processed.
	ErrNoProcessableTask = sentinel(1)
	// ErrDuplicateTask indicates that another task with the same unique key holds the uniqueness lock.
	ErrDuplicateTask = sentinel(2)
	// ErrTaskIdConflict indicates that another task with the same task ID already exist
	ErrTaskIdConflict = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoProcessableTask, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoProcessableTask):", "return http.StatusInternalServerError", "case errors.Is(err, ErrDuplicateTask):", "return http.StatusConflict", "case errors.Is(err, ErrTaskIdConflict):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrDuplicateTask": "http.StatusConflict", "ErrTaskIdConflict": "http.StatusConflict"},
		},
		// 42. mongodb/mongo-go-driver — x/mongo/driver/errors.go:65 (doc_only)
		{
			name: "MongoGoDriverErrorsToHTTPStatus", repo: "mongodb/mongo-go-driver", source: "x/mongo/driver/errors.go:65",
			url: "https://github.com/mongodb/mongo-go-driver/blob/master/x/mongo/driver/errors.go#L65", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package mongogodriver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrCursorNotFound is the cursor not found error for legacy find operations.
	ErrCursorNotFound = sentinel(1)
	// ErrUnacknowledgedWrite is returned from functions that have an unacknowledged write concern.
	ErrUnacknowledgedWrite = sentinel(2)
	// ErrUnsupportedStorageEngine is returned when a retryable write is attempted against a server that uses a storage engine that does not support retryable writes
	ErrUnsupportedStorageEngine = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCursorNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCursorNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrUnacknowledgedWrite):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnsupportedStorageEngine):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrUnacknowledgedWrite": "http.StatusInternalServerError", "ErrUnsupportedStorageEngine": "http.StatusInternalServerError"},
		},
		// 43. pion/srtp — errors.go:13 (doc_only)
		{
			name: "SrtpErrorsToHTTPStatus", repo: "pion/srtp", source: "errors.go:13",
			url: "https://github.com/pion/srtp/blob/main/errors.go#L13", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package srtp

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrFailedToVerifyAuthTag is returned when decryption fails due to invalid authentication tag.
	ErrFailedToVerifyAuthTag = sentinel(1)
	// ErrMKINotFound is returned when decryption fails due to unknown MKI value in packet.
	ErrMKINotFound = sentinel(2)
	// ErrContextOptionNotUpdatable indicates an option cannot be updated after construction.
	ErrContextOptionNotUpdatable = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrFailedToVerifyAuthTag, http.StatusUnauthorized),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrFailedToVerifyAuthTag):", "return http.StatusUnauthorized", "case errors.Is(err, ErrMKINotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrContextOptionNotUpdatable):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrContextOptionNotUpdatable": "http.StatusBadRequest", "ErrMKINotFound": "http.StatusNotFound"},
		},
		// 44. playwright-community/playwright-go — errors.go:12 (doc_only)
		{
			name: "PlaywrightGoErrorsToHTTPStatus", repo: "playwright-community/playwright-go", source: "errors.go:12",
			url: "https://github.com/mxschmitt/playwright-go/blob/main/errors.go#L12", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package playwrightgo

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrPlaywright wraps all Playwright errors. - Use errors.Is to check if the error is a Playwright error. - Use errors.As to cast an error to [Error] if you want to access "Stack".
	ErrPlaywright = sentinel(1)
	// ErrTargetClosed usually wraps a reason.
	ErrTargetClosed = sentinel(2)
	// ErrTimeout wraps timeout errors. It can be either Playwright TimeoutError or client timeout.
	ErrTimeout = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrPlaywright, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrPlaywright):", "return http.StatusInternalServerError", "case errors.Is(err, ErrTargetClosed):", "return http.StatusConflict", "case errors.Is(err, ErrTimeout):", "return http.StatusTooManyRequests"},
			sentinelMap: map[string]string{"ErrTargetClosed": "http.StatusConflict", "ErrTimeout": "http.StatusTooManyRequests"},
		},
		// 45. redis/go-redis — error.go:28 (doc_only)
		{
			name: "GoRedisErrorToHTTPStatus", repo: "redis/go-redis", source: "error.go:28",
			url: "https://github.com/redis/go-redis/blob/master/error.go#L28", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package goredis

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrClusterTopologyUnhealthy indicates that a node required by an operation is reported as unavailable by the cluster topology. Use errors.Is to match this error, which may include details about the node or slot.
	ErrClusterTopologyUnhealthy = sentinel(1)
	// ErrCrossSlot is returned when keys are used in the same Redis command and the keys are not in the same hash slot. This error is returned by Redis Cluster and will be returned by the client when TxPipeline or TxPipelined is used on a ClusterClient with keys in different slots.
	ErrCrossSlot = sentinel(2)
	// ErrNoScript is returned when EVALSHA is requested for a script digest that is not available in the script cache. Note that this error text is reproduced literally from that used by Redis.
	ErrNoScript = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrClusterTopologyUnhealthy, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrClusterTopologyUnhealthy):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCrossSlot):", "return http.StatusBadRequest", "case errors.Is(err, ErrNoScript):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrCrossSlot": "http.StatusBadRequest", "ErrNoScript": "http.StatusBadRequest"},
		},
		// 46. tailscale/tailscale — util/syspolicy/setting/errors.go:12 (doc_only)
		{
			name: "TailscaleErrorsToHTTPStatus", repo: "tailscale/tailscale", source: "util/syspolicy/setting/errors.go:12",
			url: "https://github.com/tailscale/tailscale/blob/main/util/syspolicy/setting/errors.go#L12", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package tailscale

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrNotConfigured is returned when the requested policy setting is not configured.
	ErrNotConfigured = sentinel(1)
	// ErrTypeMismatch is returned when there's a type mismatch between the actual type of the setting value and the expected type.
	ErrTypeMismatch = sentinel(2)
	// ErrNoSuchKey is returned by [DefinitionOf] when no policy setting has been registered with the specified key.  Until 2024-08-02, this error was also returned by a [Handler] when the specified key did not have a value set. While the package maintains compatibility with this usage of ErrNoSuchKey, it is recommended to return [ErrNotConfigured] from newer [source.Store] implementations.
	ErrNoSuchKey = sentinel(3)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotConfigured, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNotConfigured):", "return http.StatusBadRequest", "case errors.Is(err, ErrTypeMismatch):", "return http.StatusConflict", "case errors.Is(err, ErrNoSuchKey):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrNoSuchKey": "http.StatusNotFound", "ErrTypeMismatch": "http.StatusConflict"},
		},
		// 47. cloudwego/hertz — pkg/common/errors/errors.go:52 (msg_only)
		{
			name: "HertzErrorsToHTTPStatus", repo: "cloudwego/hertz", source: "pkg/common/errors/errors.go:52",
			url: "https://github.com/cloudwego/hertz/blob/main/pkg/common/errors/errors.go#L52", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package hertz

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrNeedMore = errors.New("need more data")
	ErrChunkedStream = errors.New("chunked stream")
	ErrBodyTooLarge = errors.New("body size exceeds the given limit")
	ErrHeaderTooLarge = errors.New("header size exceeds the given limit")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNeedMore, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNeedMore):", "return http.StatusInternalServerError", "case errors.Is(err, ErrChunkedStream):", "return http.StatusInternalServerError", "case errors.Is(err, ErrBodyTooLarge):", "return http.StatusBadRequest", "case errors.Is(err, ErrHeaderTooLarge):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrBodyTooLarge": "http.StatusBadRequest", "ErrChunkedStream": "http.StatusInternalServerError", "ErrHeaderTooLarge": "http.StatusBadRequest"},
		},
		// 48. pion/turn — internal/allocation/errors.go:9 (doc_only)
		{
			name: "TurnErrorsToHTTPStatus", repo: "pion/turn", source: "internal/allocation/errors.go:9",
			url: "https://github.com/pion/turn/blob/main/internal/allocation/errors.go#L9", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package turn

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrTCPConnectionTimeoutOrFailure: failed to create tcp connection
	ErrTCPConnectionTimeoutOrFailure = sentinel(1)
	// ErrDupeTCPConnection: tcp connection already exists for peer address
	ErrDupeTCPConnection = sentinel(2)
	// ErrSameChannelDifferentPeer is returned when a client attempts to bind a channel number that is already bound to a different peer address.
	ErrSameChannelDifferentPeer = sentinel(3)
	// ErrSamePeerDifferentChannel is returned when a client attempts to bind a peer address that is already bound to a different channel number.
	ErrSamePeerDifferentChannel = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrTCPConnectionTimeoutOrFailure, http.StatusTooManyRequests),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrTCPConnectionTimeoutOrFailure):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrDupeTCPConnection):", "return http.StatusConflict", "case errors.Is(err, ErrSameChannelDifferentPeer):", "return http.StatusConflict", "case errors.Is(err, ErrSamePeerDifferentChannel):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrDupeTCPConnection": "http.StatusConflict", "ErrSameChannelDifferentPeer": "http.StatusConflict", "ErrSamePeerDifferentChannel": "http.StatusConflict"},
		},
		// 49. resend/resend-go — errors.go:34 (msg_only)
		{
			name: "ResendGoErrorsToHTTPStatus", repo: "resend/resend-go", source: "errors.go:34",
			url: "https://github.com/resend/resend-go/blob/main/errors.go#L34", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package resendgo

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrRateLimit = errors.New("rate limit exceeded")
	ErrFailedToCreateBroadcastUpdateRequest = errors.New("[ERROR]: Failed to create Broadcasts.Update request")
	ErrFailedToCreateBroadcastSendRequest = errors.New("[ERROR]: Failed to create Broadcasts.Send request")
	ErrFailedToCreateBroadcastCreateRequest = errors.New("[ERROR]: Failed to create Broadcasts.Create request")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrRateLimit, http.StatusTooManyRequests),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrRateLimit):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrFailedToCreateBroadcastUpdateRequest):", "return http.StatusInternalServerError", "case errors.Is(err, ErrFailedToCreateBroadcastSendRequest):", "return http.StatusInternalServerError", "case errors.Is(err, ErrFailedToCreateBroadcastCreateRequest):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrFailedToCreateBroadcastCreateRequest": "http.StatusInternalServerError", "ErrFailedToCreateBroadcastSendRequest": "http.StatusInternalServerError", "ErrFailedToCreateBroadcastUpdateRequest": "http.StatusInternalServerError"},
		},
		// 50. livekit/livekit — pkg/rtc/errors.go:22 (msg_only)
		{
			name: "LivekitErrorsToHTTPStatus", repo: "livekit/livekit", source: "pkg/rtc/errors.go:22",
			url: "https://github.com/livekit/livekit/blob/master/pkg/rtc/errors.go#L22", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package livekit

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrRoomClosed = errors.New("room has already closed")
	ErrParticipantSessionClosed = errors.New("participant session is already closed")
	ErrPermissionDenied = errors.New("no permissions to access the room")
	ErrMaxParticipantsExceeded = errors.New("room has exceeded its max participants")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrRoomClosed, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrRoomClosed):", "return http.StatusConflict", "case errors.Is(err, ErrParticipantSessionClosed):", "return http.StatusConflict", "case errors.Is(err, ErrPermissionDenied):", "return http.StatusInternalServerError", "case errors.Is(err, ErrMaxParticipantsExceeded):", "return http.StatusTooManyRequests"},
			sentinelMap: map[string]string{"ErrMaxParticipantsExceeded": "http.StatusTooManyRequests", "ErrParticipantSessionClosed": "http.StatusConflict", "ErrPermissionDenied": "http.StatusInternalServerError"},
		},
		// 51. go-co-op/gocron — errors.go:9 (msg_only)
		{
			name: "GocronErrorsToHTTPStatus", repo: "go-co-op/gocron", source: "errors.go:9",
			url: "https://github.com/go-co-op/gocron/blob/v2/errors.go#L9", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package gocron

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrCronJobInvalid = errors.New("gocron: CronJob: invalid crontab")
	ErrCronJobParse = errors.New("gocron: CronJob: crontab parse failure")
	ErrDailyJobAtTimeNil = errors.New("gocron: DailyJob: atTime within atTimes must not be nil")
	ErrDailyJobAtTimesNil = errors.New("gocron: DailyJob: atTimes must not be nil")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCronJobInvalid, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCronJobInvalid):", "return http.StatusBadRequest", "case errors.Is(err, ErrCronJobParse):", "return http.StatusInternalServerError", "case errors.Is(err, ErrDailyJobAtTimeNil):", "return http.StatusBadRequest", "case errors.Is(err, ErrDailyJobAtTimesNil):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrCronJobParse": "http.StatusInternalServerError", "ErrDailyJobAtTimeNil": "http.StatusBadRequest", "ErrDailyJobAtTimesNil": "http.StatusBadRequest"},
		},
		// 52. upper/db — errors.go:30 (msg_only)
		{
			name: "DbErrorsToHTTPStatus", repo: "upper/db", source: "errors.go:30",
			url: "https://github.com/upper/db/blob/master/errors.go#L30", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package db

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrMissingAdapter = errors.New("upper: missing adapter")
	ErrAlreadyWithinTransaction = errors.New("upper: already within a transaction")
	ErrCollectionDoesNotExist = errors.New("upper: collection does not exist")
	ErrExpectingNonNilModel = errors.New("upper: expecting non nil model")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrMissingAdapter, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrMissingAdapter):", "return http.StatusBadRequest", "case errors.Is(err, ErrAlreadyWithinTransaction):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCollectionDoesNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrExpectingNonNilModel):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrAlreadyWithinTransaction": "http.StatusInternalServerError", "ErrCollectionDoesNotExist": "http.StatusNotFound", "ErrExpectingNonNilModel": "http.StatusBadRequest"},
		},
		// 53. pion/dtls — internal/errors/errors.go:13 (msg_only)
		{
			name: "DtlsErrorsToHTTPStatus", repo: "pion/dtls", source: "internal/errors/errors.go:13",
			url: "https://github.com/pion/dtls/blob/main/internal/errors/errors.go#L13", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package dtls

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrEarlyDataRequiresClaimStore = errors.New("nonzero maximum early-data size requires an EarlyDataSessionStore")
	ErrConnClosed = errors.New("conn is closed")
	ErrEpochOverflow = errors.New("epoch overflow")
	ErrInvalidContentType = errors.New("invalid content type")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrEarlyDataRequiresClaimStore, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrEarlyDataRequiresClaimStore):", "return http.StatusBadRequest", "case errors.Is(err, ErrConnClosed):", "return http.StatusConflict", "case errors.Is(err, ErrEpochOverflow):", "return http.StatusInternalServerError", "case errors.Is(err, ErrInvalidContentType):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrConnClosed": "http.StatusConflict", "ErrEpochOverflow": "http.StatusInternalServerError", "ErrInvalidContentType": "http.StatusBadRequest"},
		},
		// 54. go-git/go-git — plumbing/transport/errors.go:13 (msg_only)
		{
			name: "GoGitErrorsToHTTPStatus", repo: "go-git/go-git", source: "plumbing/transport/errors.go:13",
			url: "https://github.com/go-git/go-git/blob/main/plumbing/transport/errors.go#L13", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package gogit

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrRepositoryNotFound = errors.New("repository not found")
	ErrEmptyRemoteRepository = errors.New("remote repository is empty")
	ErrAuthenticationRequired = errors.New("authentication required")
	ErrAuthorizationFailed = errors.New("authorization failed")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrRepositoryNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrRepositoryNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrEmptyRemoteRepository):", "return http.StatusBadRequest", "case errors.Is(err, ErrAuthenticationRequired):", "return http.StatusBadRequest", "case errors.Is(err, ErrAuthorizationFailed):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrAuthenticationRequired": "http.StatusBadRequest", "ErrAuthorizationFailed": "http.StatusInternalServerError", "ErrEmptyRemoteRepository": "http.StatusBadRequest"},
		},
		// 55. filebrowser/filebrowser — errors/errors.go:9 (msg_only)
		{
			name: "FilebrowserErrorsToHTTPStatus", repo: "filebrowser/filebrowser", source: "errors/errors.go:9",
			url: "https://github.com/filebrowser/filebrowser/blob/master/errors/errors.go#L9", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package filebrowser

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrEmptyKey = errors.New("empty key")
	ErrExist = errors.New("the resource already exists")
	ErrNotExist = errors.New("the resource does not exist")
	ErrEmptyPassword = errors.New("password is empty")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrEmptyKey, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrEmptyKey):", "return http.StatusBadRequest", "case errors.Is(err, ErrExist):", "return http.StatusConflict", "case errors.Is(err, ErrNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrEmptyPassword):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrEmptyPassword": "http.StatusBadRequest", "ErrExist": "http.StatusConflict", "ErrNotExist": "http.StatusNotFound"},
		},
		// 56. go-sql-driver/mysql — errors.go:20 (msg_only)
		{
			name: "MysqlErrorsToHTTPStatus", repo: "go-sql-driver/mysql", source: "errors.go:20",
			url: "https://github.com/go-sql-driver/mysql/blob/master/errors.go#L20", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package mysql

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidConn = errors.New("invalid connection")
	ErrMalformPkt = errors.New("malformed packet")
	ErrNoTLS = errors.New("TLS requested but server does not support TLS")
	ErrCleartextPassword = errors.New("this user requires clear text authentication. If you still want to use it, please add 'allowCleartextPasswords=1' to your DSN")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidConn, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidConn):", "return http.StatusBadRequest", "case errors.Is(err, ErrMalformPkt):", "return http.StatusBadRequest", "case errors.Is(err, ErrNoTLS):", "return http.StatusBadRequest", "case errors.Is(err, ErrCleartextPassword):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCleartextPassword": "http.StatusInternalServerError", "ErrMalformPkt": "http.StatusBadRequest", "ErrNoTLS": "http.StatusBadRequest"},
		},
		// 57. golang-jwt/jwt — errors.go:10 (msg_only)
		{
			name: "JwtErrorsToHTTPStatus", repo: "golang-jwt/jwt", source: "errors.go:10",
			url: "https://github.com/golang-jwt/jwt/blob/main/errors.go#L10", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package jwt

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidKey = errors.New("key is invalid")
	ErrInvalidKeyType = errors.New("key is of invalid type")
	ErrHashUnavailable = errors.New("the requested hash function is unavailable")
	ErrTokenMalformed = errors.New("token is malformed")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidKey, http.StatusUnauthorized),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidKey):", "return http.StatusUnauthorized", "case errors.Is(err, ErrInvalidKeyType):", "return http.StatusBadRequest", "case errors.Is(err, ErrHashUnavailable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrTokenMalformed):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrHashUnavailable": "http.StatusInternalServerError", "ErrInvalidKeyType": "http.StatusBadRequest", "ErrTokenMalformed": "http.StatusBadRequest"},
		},
		// 58. supabase/auth — internal/utilities/siwe/errors.go:10 (msg_only)
		{
			name: "AuthErrorsToHTTPStatus", repo: "supabase/auth", source: "internal/utilities/siwe/errors.go:10",
			url: "https://github.com/supabase/auth/blob/master/internal/utilities/siwe/errors.go#L10", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package auth

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrMessageTooShort = errors.New("siwe: message needs at least 6 lines")
	ErrInvalidHeader = errors.New("siwe: message first line does not end in \\\" wants you to sign in with your Ethereum account:\\\"")
	ErrInvalidDomain = errors.New("siwe: domain in first line of message is not valid")
	ErrInvalidAddress = errors.New("siwe: wallet address is not a valid Ethereum address")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrMessageTooShort, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrMessageTooShort):", "return http.StatusInternalServerError", "case errors.Is(err, ErrInvalidHeader):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidDomain):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidAddress):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalidAddress": "http.StatusBadRequest", "ErrInvalidDomain": "http.StatusBadRequest", "ErrInvalidHeader": "http.StatusBadRequest"},
		},
		// 59. drone/drone — store/errors.go:20 (msg_only)
		{
			name: "DroneErrorsToHTTPStatus", repo: "drone/drone", source: "store/errors.go:20",
			url: "https://github.com/harness/harness/blob/main/store/errors.go#L20", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package drone

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrResourceNotFound = errors.New("resource not found")
	ErrDuplicate = errors.New("resource is a duplicate")
	ErrForeignKeyViolation = errors.New("foreign resource does not exists")
	ErrVersionConflict = errors.New("resource version conflict")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrResourceNotFound, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrResourceNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrDuplicate):", "return http.StatusConflict", "case errors.Is(err, ErrForeignKeyViolation):", "return http.StatusNotFound", "case errors.Is(err, ErrVersionConflict):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrDuplicate": "http.StatusConflict", "ErrForeignKeyViolation": "http.StatusNotFound", "ErrVersionConflict": "http.StatusConflict"},
		},
		// 60. gogs/gogs — internal/git/error.go:12 (msg_only)
		{
			name: "GogsErrorToHTTPStatus", repo: "gogs/gogs", source: "internal/git/error.go:12",
			url: "https://github.com/gogs/gogs/blob/main/internal/git/error.go#L12", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package gogs

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrParentNotExist = errors.New("parent does not exist")
	ErrSubmoduleNotExist = errors.New("submodule does not exist")
	ErrRevisionNotExist = errors.New("revision does not exist")
	ErrRemoteNotExist = errors.New("remote does not exist")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrParentNotExist, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrParentNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrSubmoduleNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrRevisionNotExist):", "return http.StatusNotFound", "case errors.Is(err, ErrRemoteNotExist):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrRemoteNotExist": "http.StatusNotFound", "ErrRevisionNotExist": "http.StatusNotFound", "ErrSubmoduleNotExist": "http.StatusNotFound"},
		},
		// 61. rosedblabs/rosedb — errors.go:6 (msg_only)
		{
			name: "RosedbErrorsToHTTPStatus", repo: "rosedblabs/rosedb", source: "errors.go:6",
			url: "https://github.com/rosedblabs/rosedb/blob/main/errors.go#L6", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package rosedb

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrKeyIsEmpty = errors.New("the key is empty")
	ErrKeyNotFound = errors.New("key not found in database")
	ErrDatabaseIsUsing = errors.New("the database directory is used by another process")
	ErrReadOnlyBatch = errors.New("the batch is read only")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrKeyIsEmpty, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrKeyIsEmpty):", "return http.StatusBadRequest", "case errors.Is(err, ErrKeyNotFound):", "return http.StatusNotFound", "case errors.Is(err, ErrDatabaseIsUsing):", "return http.StatusInternalServerError", "case errors.Is(err, ErrReadOnlyBatch):", "return http.StatusForbidden"},
			sentinelMap: map[string]string{"ErrDatabaseIsUsing": "http.StatusInternalServerError", "ErrKeyNotFound": "http.StatusNotFound", "ErrReadOnlyBatch": "http.StatusForbidden"},
		},
		// 62. goccy/go-yaml — error.go:11 (msg_only)
		{
			name: "GoYamlErrorToHTTPStatus", repo: "goccy/go-yaml", source: "error.go:11",
			url: "https://github.com/goccy/go-yaml/blob/master/error.go#L11", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package goyaml

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidQuery = errors.New("invalid query")
	ErrInvalidPath = errors.New("invalid path instance")
	ErrInvalidPathString = errors.New("invalid path string")
	ErrNotFoundNode = errors.New("node not found")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidQuery, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidQuery):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidPath):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidPathString):", "return http.StatusBadRequest", "case errors.Is(err, ErrNotFoundNode):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrInvalidPath": "http.StatusBadRequest", "ErrInvalidPathString": "http.StatusBadRequest", "ErrNotFoundNode": "http.StatusNotFound"},
		},
		// 63. meilisearch/meilisearch-go — error.go:560 (msg_only)
		{
			name: "MeilisearchGoErrorToHTTPStatus", repo: "meilisearch/meilisearch-go", source: "error.go:560",
			url: "https://github.com/meilisearch/meilisearch-go/blob/main/error.go#L560", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package meilisearchgo

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidRequestMethod = errors.New("request body is not expected for GET and HEAD requests")
	ErrRequestBodyWithoutContentType = errors.New("request body without Content-Type is not allowed")
	ErrNoSearchRequest = errors.New("no search request provided")
	ErrNoFacetSearchRequest = errors.New("no search facet request provided")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidRequestMethod, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidRequestMethod):", "return http.StatusBadRequest", "case errors.Is(err, ErrRequestBodyWithoutContentType):", "return http.StatusForbidden", "case errors.Is(err, ErrNoSearchRequest):", "return http.StatusBadRequest", "case errors.Is(err, ErrNoFacetSearchRequest):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrNoFacetSearchRequest": "http.StatusBadRequest", "ErrNoSearchRequest": "http.StatusBadRequest", "ErrRequestBodyWithoutContentType": "http.StatusForbidden"},
		},
		// 64. navidrome/navidrome — model/errors.go:11 (msg_only)
		{
			name: "NavidromeErrorsToHTTPStatus", repo: "navidrome/navidrome", source: "model/errors.go:11",
			url: "https://github.com/navidrome/navidrome/blob/master/model/errors.go#L11", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package navidrome

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidAuth = errors.New("invalid authentication")
	ErrExpired = errors.New("access expired")
	ErrNotAvailable = errors.New("functionality not available")
	ErrValidation = errors.New("validation error")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInvalidAuth, http.StatusUnauthorized),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInvalidAuth):", "return http.StatusUnauthorized", "case errors.Is(err, ErrExpired):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNotAvailable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrValidation):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrExpired": "http.StatusInternalServerError", "ErrNotAvailable": "http.StatusInternalServerError", "ErrValidation": "http.StatusInternalServerError"},
		},
		// 65. vitessio/vitess — go/vt/schemadiff/errors.go:29 (msg_only)
		{
			name: "VitessErrorsToHTTPStatus", repo: "vitessio/vitess", source: "go/vt/schemadiff/errors.go:29",
			url: "https://github.com/vitessio/vitess/blob/main/go/vt/schemadiff/errors.go#L29", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package vitess

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrEntityTypeMismatch = errors.New("mismatched entity type")
	ErrStrictIndexOrderingUnsupported = errors.New("strict index ordering is unsupported")
	ErrUnexpectedDiffAction = errors.New("unexpected diff action")
	ErrUnexpectedTableSpec = errors.New("unexpected table spec")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrEntityTypeMismatch, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrEntityTypeMismatch):", "return http.StatusConflict", "case errors.Is(err, ErrStrictIndexOrderingUnsupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnexpectedDiffAction):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUnexpectedTableSpec):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrStrictIndexOrderingUnsupported": "http.StatusInternalServerError", "ErrUnexpectedDiffAction": "http.StatusInternalServerError", "ErrUnexpectedTableSpec": "http.StatusInternalServerError"},
		},
		// 66. woodpecker-ci/woodpecker — server/rpc/errors.go:20 (msg_only)
		{
			name: "WoodpeckerErrorsToHTTPStatus", repo: "woodpecker-ci/woodpecker", source: "server/rpc/errors.go:20",
			url: "https://github.com/woodpecker-ci/woodpecker/blob/main/server/rpc/errors.go#L20", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package woodpecker

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrAgentIllegalWorkflowReRunStateChange = errors.New("workflow was already marked as finished")
	ErrAgentIllegalWorkflowRun = errors.New("workflow is currently in blocked state")
	ErrAgentIllegalLogStreaming = errors.New("agent can not append logs to a step that is marked not running")
	ErrAgentIllegalRepo = errors.New("agent is not allowed to interact with repo")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrAgentIllegalWorkflowReRunStateChange, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrAgentIllegalWorkflowReRunStateChange):", "return http.StatusBadRequest", "case errors.Is(err, ErrAgentIllegalWorkflowRun):", "return http.StatusForbidden", "case errors.Is(err, ErrAgentIllegalLogStreaming):", "return http.StatusBadRequest", "case errors.Is(err, ErrAgentIllegalRepo):", "return http.StatusForbidden"},
			sentinelMap: map[string]string{"ErrAgentIllegalLogStreaming": "http.StatusBadRequest", "ErrAgentIllegalRepo": "http.StatusForbidden", "ErrAgentIllegalWorkflowRun": "http.StatusForbidden"},
		},
		// 67. hashicorp/nomad — nomad/structs/errors.go:88 (msg_only)
		{
			name: "NomadErrorsToHTTPStatus", repo: "hashicorp/nomad", source: "nomad/structs/errors.go:88",
			url: "https://github.com/hashicorp/nomad/blob/main/nomad/structs/errors.go#L88", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package nomad

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrCSIClientRPCIgnorable = errors.New("CSI client error (ignorable)")
	ErrCSIClientRPCRetryable = errors.New("CSI client error (retryable)")
	ErrCSIVolumeMaxClaims = errors.New("volume max claims reached")
	ErrCSIVolumeUnschedulable = errors.New("volume is currently unschedulable")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCSIClientRPCIgnorable, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCSIClientRPCIgnorable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCSIClientRPCRetryable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCSIVolumeMaxClaims):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrCSIVolumeUnschedulable):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCSIClientRPCRetryable": "http.StatusInternalServerError", "ErrCSIVolumeMaxClaims": "http.StatusTooManyRequests", "ErrCSIVolumeUnschedulable": "http.StatusInternalServerError"},
		},
		// 68. abiosoft/colima — util/downloader/errors.go:14 (msg_only)
		{
			name: "ColimaErrorsToHTTPStatus", repo: "abiosoft/colima", source: "util/downloader/errors.go:14",
			url: "https://github.com/abiosoft/colima/blob/main/util/downloader/errors.go#L14", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package colima

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrNetworkConnection = errors.New("network connection error")
	ErrHTTPStatus = errors.New("HTTP error")
	ErrResumeFailed = errors.New("resume failed")
	ErrSHAValidation = errors.New("SHA validation failed")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNetworkConnection, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNetworkConnection):", "return http.StatusInternalServerError", "case errors.Is(err, ErrHTTPStatus):", "return http.StatusInternalServerError", "case errors.Is(err, ErrResumeFailed):", "return http.StatusInternalServerError", "case errors.Is(err, ErrSHAValidation):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrHTTPStatus": "http.StatusInternalServerError", "ErrResumeFailed": "http.StatusInternalServerError", "ErrSHAValidation": "http.StatusInternalServerError"},
		},
		// 69. spf13/afero — gcsfs/errors.go:27 (msg_only)
		{
			name: "AferoErrorsToHTTPStatus", repo: "spf13/afero", source: "gcsfs/errors.go:27",
			url: "https://github.com/spf13/afero/blob/master/gcsfs/errors.go#L27", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package afero

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrNoBucketInName = errors.New("no bucket name found in the name")
	ErrFileClosed = errors.New("file is closed")
	ErrOutOfRange = errors.New("out of range")
	ErrEmptyObjectName = errors.New("storage: object name is empty")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoBucketInName, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoBucketInName):", "return http.StatusBadRequest", "case errors.Is(err, ErrFileClosed):", "return http.StatusConflict", "case errors.Is(err, ErrOutOfRange):", "return http.StatusBadRequest", "case errors.Is(err, ErrEmptyObjectName):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrEmptyObjectName": "http.StatusBadRequest", "ErrFileClosed": "http.StatusConflict", "ErrOutOfRange": "http.StatusBadRequest"},
		},
		// 70. go-chi/chi — _examples/versions/data/errors.go:11 (msg_only)
		{
			name: "ChiErrorsToHTTPStatus", repo: "go-chi/chi", source: "_examples/versions/data/errors.go:11",
			url: "https://github.com/go-chi/chi/blob/master/_examples/versions/data/errors.go#L11", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package chi

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrUnauthorized = errors.New("Unauthorized")
	ErrForbidden = errors.New("Forbidden")
	ErrNotFound = errors.New("Resource not found")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrUnauthorized, http.StatusUnauthorized),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrUnauthorized):", "return http.StatusUnauthorized", "case errors.Is(err, ErrForbidden):", "return http.StatusForbidden", "case errors.Is(err, ErrNotFound):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrForbidden": "http.StatusForbidden", "ErrNotFound": "http.StatusNotFound"},
		},
		// 71. go-gitea/gitea — models/user/error.go:101 (msg_only)
		{
			name: "GiteaErrorToHTTPStatus", repo: "go-gitea/gitea", source: "models/user/error.go:101",
			url: "https://github.com/go-gitea/gitea/blob/main/models/user/error.go#L101", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package gitea

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrBotCanNotBeAdmin = errors.New("bot user can not be a site administrator")
	ErrBotMustBeLocal = errors.New("bot user must use local authentication")
	ErrUserTypeCanNotConvert = errors.New("user type can not be converted")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrBotCanNotBeAdmin, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrBotCanNotBeAdmin):", "return http.StatusInternalServerError", "case errors.Is(err, ErrBotMustBeLocal):", "return http.StatusInternalServerError", "case errors.Is(err, ErrUserTypeCanNotConvert):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrBotMustBeLocal": "http.StatusInternalServerError", "ErrUserTypeCanNotConvert": "http.StatusBadRequest"},
		},
		// 72. grafana/tempo — modules/backendscheduler/error.go:6 (msg_only)
		{
			name: "TempoErrorToHTTPStatus", repo: "grafana/tempo", source: "modules/backendscheduler/error.go:6",
			url: "https://github.com/grafana/tempo/blob/main/modules/backendscheduler/error.go#L6", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package tempo

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrFlushFailed = errors.New("failed to flush cache to store")
	ErrNoJobsFound = errors.New("no jobs found")
	ErrNilJob = errors.New("nil job received")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrFlushFailed, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrFlushFailed):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoJobsFound):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNilJob):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrNilJob": "http.StatusBadRequest", "ErrNoJobsFound": "http.StatusInternalServerError"},
		},
		// 73. syncthing/syncthing — lib/protocol/errors.go:12 (msg_only)
		{
			name: "SyncthingErrorsToHTTPStatus", repo: "syncthing/syncthing", source: "lib/protocol/errors.go:12",
			url: "https://github.com/syncthing/syncthing/blob/main/lib/protocol/errors.go#L12", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package syncthing

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrGeneric = errors.New("generic error")
	ErrNoSuchFile = errors.New("no such file")
	ErrInvalid = errors.New("file is invalid")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrGeneric, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrGeneric):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoSuchFile):", "return http.StatusNotFound", "case errors.Is(err, ErrInvalid):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalid": "http.StatusBadRequest", "ErrNoSuchFile": "http.StatusNotFound"},
		},
		// 74. nats-io/nats-server — server/errors.go:36 (zero_evidence)
		{
			name: "NatsServerErrorsPart2ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:36",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L36", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrAuthProxyNotTrusted = errors.New("proxy is not trusted")
	ErrAuthProxyRequired = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrAuthProxyNotTrusted, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 75. nats-io/nats-server — server/errors.go:49 (zero_evidence)
		{
			name: "NatsServerErrorsPart3ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:49",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L49", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrReservedPublishSubject = errors.New("reserved internal subject")
	ErrBadPublishSubject = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrReservedPublishSubject, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 76. nats-io/nats-server — server/errors.go:61 (zero_evidence)
		{
			name: "NatsServerErrorsPart4ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:61",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L61", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrBadClientProtocol = errors.New("invalid client protocol")
	ErrTooManyConnections = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrBadClientProtocol, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 77. nats-io/nats-server — server/errors.go:76 (zero_evidence)
		{
			name: "NatsServerErrorsPart5ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:76",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L76", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrTooManySubs = errors.New("maximum subscriptions exceeded")
	ErrTooManySubTokens = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrTooManySubs, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 78. nats-io/nats-server — server/errors.go:91 (zero_evidence)
		{
			name: "NatsServerErrorsPart6ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:91",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L91", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrLeafNodeHasSameClusterName = errors.New("remote leafnode has same cluster name")
	ErrLeafNodeDisabled = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrLeafNodeHasSameClusterName, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 79. nats-io/nats-server — server/errors.go:105 (zero_evidence)
		{
			name: "NatsServerErrorsPart7ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:105",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L105", evidenceLevel: "zero_evidence", expectFailClosed: true,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrBadAccount = errors.New("bad account")
	ErrReservedAccount = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrBadAccount, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{},
			sentinelMap: map[string]string{},
		},
		// 80. nats-io/nats-server — server/errors.go:117 (msg_only)
		{
			name: "NatsServerErrorsPart8ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:117",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L117", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrBadServiceType = errors.New("bad service response type")
	ErrBadSampling = errors.New("bad sampling percentage, should be 1-100")
	ErrAccountValidation = errors.New("account validation failed")
	ErrAccountExpired = errors.New("account expired")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrBadServiceType, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrBadServiceType):", "return http.StatusBadRequest", "case errors.Is(err, ErrBadSampling):", "return http.StatusBadRequest", "case errors.Is(err, ErrAccountValidation):", "return http.StatusInternalServerError", "case errors.Is(err, ErrAccountExpired):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrAccountExpired": "http.StatusInternalServerError", "ErrAccountValidation": "http.StatusInternalServerError", "ErrBadSampling": "http.StatusBadRequest"},
		},
		// 81. nats-io/nats-server — server/errors.go:129 (msg_only)
		{
			name: "NatsServerErrorsPart9ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:129",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L129", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrNoAccountResolver = errors.New("account resolver missing")
	ErrAccountResolverUpdateTooSoon = errors.New("account resolver update too soon")
	ErrAccountResolverSameClaims = errors.New("account resolver no new claims")
	ErrStreamImportAuthorization = errors.New("stream import not authorized")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoAccountResolver, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoAccountResolver):", "return http.StatusBadRequest", "case errors.Is(err, ErrAccountResolverUpdateTooSoon):", "return http.StatusBadRequest", "case errors.Is(err, ErrAccountResolverSameClaims):", "return http.StatusInternalServerError", "case errors.Is(err, ErrStreamImportAuthorization):", "return http.StatusForbidden"},
			sentinelMap: map[string]string{"ErrAccountResolverSameClaims": "http.StatusInternalServerError", "ErrAccountResolverUpdateTooSoon": "http.StatusBadRequest", "ErrStreamImportAuthorization": "http.StatusForbidden"},
		},
		// 82. nats-io/nats-server — server/errors.go:141 (msg_only)
		{
			name: "NatsServerErrorsPart10ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:141",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L141", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrStreamImportBadPrefix = errors.New("stream import prefix can not contain wildcard tokens")
	ErrStreamImportDuplicate = errors.New("stream import already exists")
	ErrServiceImportAuthorization = errors.New("service import not authorized")
	ErrImportFormsCycle = errors.New("import forms a cycle")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrStreamImportBadPrefix, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrStreamImportBadPrefix):", "return http.StatusInternalServerError", "case errors.Is(err, ErrStreamImportDuplicate):", "return http.StatusConflict", "case errors.Is(err, ErrServiceImportAuthorization):", "return http.StatusForbidden", "case errors.Is(err, ErrImportFormsCycle):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrImportFormsCycle": "http.StatusInternalServerError", "ErrServiceImportAuthorization": "http.StatusForbidden", "ErrStreamImportDuplicate": "http.StatusConflict"},
		},
		// 83. nats-io/nats-server — server/errors.go:153 (msg_only)
		{
			name: "NatsServerErrorsPart11ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:153",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L153", evidenceLevel: "msg_only", expectFailClosed: false,
			src: `package natsserver

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrCycleSearchDepth = errors.New("search cycle depth exhausted")
	ErrClientOrRouteConnectedToGatewayPort = errors.New("attempted to connect to gateway port")
	ErrWrongGateway = errors.New("wrong gateway")
	ErrGatewayNameHasSpaces = errors.New("gateway name cannot contain spaces")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCycleSearchDepth, http.StatusTooManyRequests),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCycleSearchDepth):", "return http.StatusTooManyRequests", "case errors.Is(err, ErrClientOrRouteConnectedToGatewayPort):", "return http.StatusInternalServerError", "case errors.Is(err, ErrWrongGateway):", "return http.StatusBadRequest", "case errors.Is(err, ErrGatewayNameHasSpaces):", "return http.StatusForbidden"},
			sentinelMap: map[string]string{"ErrClientOrRouteConnectedToGatewayPort": "http.StatusInternalServerError", "ErrGatewayNameHasSpaces": "http.StatusForbidden", "ErrWrongGateway": "http.StatusBadRequest"},
		},
		// 84. nats-io/nats-server — server/errors.go:169 (doc_only)
		{
			name: "NatsServerErrorsPart12ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:169",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L169", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package natsserver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrNoSysAccount is returned when an attempt to publish or subscribe is made when there is no internal system account defined.
	ErrNoSysAccount = sentinel(1)
	// ErrRevocation is returned when a credential has been revoked.
	ErrRevocation = sentinel(2)
	// ErrServerNotRunning is used to signal an error that a server is not running.
	ErrServerNotRunning = sentinel(3)
	// ErrConfigReloadNotSupported signals a config change that requires a restart instead of a reload.
	ErrConfigReloadNotSupported = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoSysAccount, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoSysAccount):", "return http.StatusInternalServerError", "case errors.Is(err, ErrRevocation):", "return http.StatusUnauthorized", "case errors.Is(err, ErrServerNotRunning):", "return http.StatusInternalServerError", "case errors.Is(err, ErrConfigReloadNotSupported):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrConfigReloadNotSupported": "http.StatusInternalServerError", "ErrRevocation": "http.StatusUnauthorized", "ErrServerNotRunning": "http.StatusInternalServerError"},
		},
		// 85. nats-io/nats-server — server/errors.go:181 (doc_only)
		{
			name: "NatsServerErrorsPart13ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:181",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L181", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package natsserver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrServerNameHasSpaces signals that the server name contains spaces, which is not allowed.
	ErrServerNameHasSpaces = sentinel(1)
	// ErrBadMsgHeader signals the parser detected a bad message header
	ErrBadMsgHeader = sentinel(2)
	// ErrMsgHeadersNotSupported signals the parser detected a message header but they are not supported on this server.
	ErrMsgHeadersNotSupported = sentinel(3)
	// ErrNoRespondersRequiresHeaders signals that a client needs to have headers on if they want no responders behavior.
	ErrNoRespondersRequiresHeaders = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrServerNameHasSpaces, http.StatusForbidden),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrServerNameHasSpaces):", "return http.StatusForbidden", "case errors.Is(err, ErrBadMsgHeader):", "return http.StatusBadRequest", "case errors.Is(err, ErrMsgHeadersNotSupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoRespondersRequiresHeaders):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrBadMsgHeader": "http.StatusBadRequest", "ErrMsgHeadersNotSupported": "http.StatusInternalServerError", "ErrNoRespondersRequiresHeaders": "http.StatusBadRequest"},
		},
		// 86. nats-io/nats-server — server/errors.go:195 (doc_only)
		{
			name: "NatsServerErrorsPart14ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:195",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L195", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package natsserver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrClusterNameConfigConflict signals that the options for cluster name in cluster and gateway are in conflict.
	ErrClusterNameConfigConflict = sentinel(1)
	// ErrClusterNameRemoteConflict signals that a remote server has a different cluster name.
	ErrClusterNameRemoteConflict = sentinel(2)
	// ErrClusterNameHasSpaces signals that the cluster name contains spaces, which is not allowed.
	ErrClusterNameHasSpaces = sentinel(3)
	// ErrClusterNameReserved signals that the cluster name is reserved for internal protocol use.
	ErrClusterNameReserved = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrClusterNameConfigConflict, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrClusterNameConfigConflict):", "return http.StatusConflict", "case errors.Is(err, ErrClusterNameRemoteConflict):", "return http.StatusConflict", "case errors.Is(err, ErrClusterNameHasSpaces):", "return http.StatusForbidden", "case errors.Is(err, ErrClusterNameReserved):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrClusterNameHasSpaces": "http.StatusForbidden", "ErrClusterNameRemoteConflict": "http.StatusConflict", "ErrClusterNameReserved": "http.StatusInternalServerError"},
		},
		// 87. nats-io/nats-server — server/errors.go:207 (doc_only)
		{
			name: "NatsServerErrorsPart15ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:207",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L207", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package natsserver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrMalformedSubject is returned when a subscription is made with a subject that does not conform to subject rules.
	ErrMalformedSubject = sentinel(1)
	// ErrSubscribePermissionViolation is returned when processing of a subscription fails due to permissions.
	ErrSubscribePermissionViolation = sentinel(2)
	// ErrNoTransforms signals no subject transforms are available to map this subject.
	ErrNoTransforms = sentinel(3)
	// ErrCertNotPinned is returned when pinned certs are set and the certificate is not in it
	ErrCertNotPinned = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrMalformedSubject, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrMalformedSubject):", "return http.StatusBadRequest", "case errors.Is(err, ErrSubscribePermissionViolation):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoTransforms):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCertNotPinned):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCertNotPinned": "http.StatusInternalServerError", "ErrNoTransforms": "http.StatusInternalServerError", "ErrSubscribePermissionViolation": "http.StatusInternalServerError"},
		},
		// 88. nats-io/nats-server — server/errors.go:220 (doc_only)
		{
			name: "NatsServerErrorsPart16ToHTTPStatus", repo: "nats-io/nats-server", source: "server/errors.go:220",
			url: "https://github.com/nats-io/nats-server/blob/main/server/errors.go#L220", evidenceLevel: "doc_only", expectFailClosed: false,
			src: `package natsserver

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrDuplicateServerName is returned when processing a server remote connection and the server reports that this server name is already used in the cluster.
	ErrDuplicateServerName = sentinel(1)
	// ErrMinimumVersionRequired is returned when a connection is not at the minimum version required.
	ErrMinimumVersionRequired = sentinel(2)
	// ErrLeafNodeMinVersionRejected is the leafnode protocol error prefix used when rejecting a remote due to leafnodes.min_version.
	ErrLeafNodeMinVersionRejected = sentinel(3)
	// ErrInvalidMappingDestination is used for all subject mapping destination errors
	ErrInvalidMappingDestination = sentinel(4)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrDuplicateServerName, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrDuplicateServerName):", "return http.StatusConflict", "case errors.Is(err, ErrMinimumVersionRequired):", "return http.StatusBadRequest", "case errors.Is(err, ErrLeafNodeMinVersionRejected):", "return http.StatusBadRequest", "case errors.Is(err, ErrInvalidMappingDestination):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrInvalidMappingDestination": "http.StatusBadRequest", "ErrLeafNodeMinVersionRejected": "http.StatusBadRequest", "ErrMinimumVersionRequired": "http.StatusBadRequest"},
		},
		// 89. containers/podman — libpod/define/errors.go:30 (mixed)
		{
			name: "PodmanErrorsPart2ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:30",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L30", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrNoSuchExitCode = errors.New("no such exit code")
	// ErrNoSuchQuadlet indicates the requested quadlet does not exist
	ErrNoSuchQuadlet = errors.New("no such quadlet")
	// ErrDepExists indicates that the current object has dependencies and cannot be removed before them.
	ErrDepExists = errors.New("dependency exists")
	// ErrNoAliases indicates that the container does not have any network aliases.
	ErrNoAliases = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoSuchExitCode, http.StatusNotFound),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoSuchExitCode):", "return http.StatusNotFound", "case errors.Is(err, ErrNoSuchQuadlet):", "return http.StatusNotFound", "case errors.Is(err, ErrDepExists):", "return http.StatusConflict", "case errors.Is(err, ErrNoAliases):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrDepExists": "http.StatusConflict", "ErrNoAliases": "http.StatusInternalServerError", "ErrNoSuchQuadlet": "http.StatusNotFound"},
		},
		// 90. containers/podman — libpod/define/errors.go:45 (mixed)
		{
			name: "PodmanErrorsPart3ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:45",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L45", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrMissingPlugin = errors.New("required plugin missing")
	// ErrCtrExists indicates a container with the same name or ID already exists
	ErrCtrExists = errors.New("container already exists")
	// ErrPodExists indicates a pod with the same name or ID already exists
	ErrPodExists = errors.New("pod already exists")
	// ErrImageExists indicates an image with the same ID already exists
	ErrImageExists = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrMissingPlugin, http.StatusBadRequest),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrMissingPlugin):", "return http.StatusBadRequest", "case errors.Is(err, ErrCtrExists):", "return http.StatusConflict", "case errors.Is(err, ErrPodExists):", "return http.StatusConflict", "case errors.Is(err, ErrImageExists):", "return http.StatusConflict"},
			sentinelMap: map[string]string{"ErrCtrExists": "http.StatusConflict", "ErrImageExists": "http.StatusConflict", "ErrPodExists": "http.StatusConflict"},
		},
		// 91. containers/podman — libpod/define/errors.go:55 (mixed)
		{
			name: "PodmanErrorsPart4ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:55",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L55", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrVolumeExists = errors.New("volume already exists")
	// ErrExecSessionExists indicates an exec session with the same ID already exists.
	ErrExecSessionExists = errors.New("exec session already exists")
	// ErrCtrStateInvalid indicates a container is in an improper state for the requested operation
	ErrCtrStateInvalid = errors.New("container state improper")
	// ErrCtrStateRunning indicates a container is running.
	ErrCtrStateRunning = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrVolumeExists, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrVolumeExists):", "return http.StatusConflict", "case errors.Is(err, ErrExecSessionExists):", "return http.StatusConflict", "case errors.Is(err, ErrCtrStateInvalid):", "return http.StatusBadRequest", "case errors.Is(err, ErrCtrStateRunning):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrCtrStateInvalid": "http.StatusBadRequest", "ErrCtrStateRunning": "http.StatusInternalServerError", "ErrExecSessionExists": "http.StatusConflict"},
		},
		// 92. containers/podman — libpod/define/errors.go:70 (mixed)
		{
			name: "PodmanErrorsPart5ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:70",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L70", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrQuadletRunning = errors.New("quadlet is running")
	// ErrExecSessionStateInvalid indicates that an exec session is in an improper state for the requested operation
	ErrExecSessionStateInvalid = errors.New("exec session state improper")
	// ErrVolumeBeingUsed indicates that a volume is being used by at least one container
	ErrVolumeBeingUsed = errors.New("volume is being used")
	// ErrRuntimeFinalized indicates that the runtime has already been created and cannot be modified
	ErrRuntimeFinalized = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrQuadletRunning, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrQuadletRunning):", "return http.StatusInternalServerError", "case errors.Is(err, ErrExecSessionStateInvalid):", "return http.StatusBadRequest", "case errors.Is(err, ErrVolumeBeingUsed):", "return http.StatusInternalServerError", "case errors.Is(err, ErrRuntimeFinalized):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrExecSessionStateInvalid": "http.StatusBadRequest", "ErrRuntimeFinalized": "http.StatusInternalServerError", "ErrVolumeBeingUsed": "http.StatusInternalServerError"},
		},
		// 93. containers/podman — libpod/define/errors.go:82 (mixed)
		{
			name: "PodmanErrorsPart6ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:82",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L82", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrCtrFinalized = errors.New("container has been finalized")
	// ErrPodFinalized indicates that the pod has already been created and cannot be modified
	ErrPodFinalized = errors.New("pod has been finalized")
	// ErrVolumeFinalized indicates that the volume has already been created and cannot be modified
	ErrVolumeFinalized = errors.New("volume has been finalized")
	// ErrEmptyID indicates that an empty ID was passed
	ErrEmptyID = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCtrFinalized, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCtrFinalized):", "return http.StatusInternalServerError", "case errors.Is(err, ErrPodFinalized):", "return http.StatusInternalServerError", "case errors.Is(err, ErrVolumeFinalized):", "return http.StatusInternalServerError", "case errors.Is(err, ErrEmptyID):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrEmptyID": "http.StatusBadRequest", "ErrPodFinalized": "http.StatusInternalServerError", "ErrVolumeFinalized": "http.StatusInternalServerError"},
		},
		// 94. containers/podman — libpod/define/errors.go:96 (mixed)
		{
			name: "PodmanErrorsPart7ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:96",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L96", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrInternal = errors.New("internal libpod error")
	// ErrPodPartialFail indicates that a pod operation was only partially successful, and some containers within the pod failed.
	ErrPodPartialFail = errors.New("some containers failed")
	// ErrWillDeadlock indicates that the requested operation will cause a deadlock. This is usually caused by upgrade issues, and is resolved by renumbering the locks.
	ErrWillDeadlock = errors.New("deadlock due to lock mismatch")
	// ErrNoCgroups indicates that the container does not have its own Cgroup.
	ErrNoCgroups = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrInternal, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrInternal):", "return http.StatusInternalServerError", "case errors.Is(err, ErrPodPartialFail):", "return http.StatusInternalServerError", "case errors.Is(err, ErrWillDeadlock):", "return http.StatusConflict", "case errors.Is(err, ErrNoCgroups):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrNoCgroups": "http.StatusInternalServerError", "ErrPodPartialFail": "http.StatusInternalServerError", "ErrWillDeadlock": "http.StatusConflict"},
		},
		// 95. containers/podman — libpod/define/errors.go:116 (mixed)
		{
			name: "PodmanErrorsPart8ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:116",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L116", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrNoLogs = errors.New("this container is not logging output")
	// ErrRootless indicates that the given command cannot but run without root.
	ErrRootless = errors.New("operation requires root privileges")
	// ErrRuntimeStopped indicates that the runtime has already been shut down and no further operations can be performed on it
	ErrRuntimeStopped = errors.New("runtime has already been stopped")
	// ErrCtrStopped indicates that the requested container is not running and the requested operation cannot be performed until it is started
	ErrCtrStopped = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNoLogs, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNoLogs):", "return http.StatusInternalServerError", "case errors.Is(err, ErrRootless):", "return http.StatusInternalServerError", "case errors.Is(err, ErrRuntimeStopped):", "return http.StatusInternalServerError", "case errors.Is(err, ErrCtrStopped):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrCtrStopped": "http.StatusBadRequest", "ErrRootless": "http.StatusInternalServerError", "ErrRuntimeStopped": "http.StatusInternalServerError"},
		},
		// 96. containers/podman — libpod/define/errors.go:131 (mixed)
		{
			name: "PodmanErrorsPart9ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:131",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L131", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrCtrRemoved = errors.New("container has already been removed")
	// ErrPodRemoved indicates that the pod has already been removed and no further operations can be performed on it
	ErrPodRemoved = errors.New("pod has already been removed")
	// ErrVolumeRemoved indicates that the volume has already been removed and no further operations can be performed on it
	ErrVolumeRemoved = errors.New("volume has already been removed")
	// ErrExecSessionRemoved indicates that the exec session has already been removed and no further operations can be performed on it.
	ErrExecSessionRemoved = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrCtrRemoved, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrCtrRemoved):", "return http.StatusInternalServerError", "case errors.Is(err, ErrPodRemoved):", "return http.StatusInternalServerError", "case errors.Is(err, ErrVolumeRemoved):", "return http.StatusInternalServerError", "case errors.Is(err, ErrExecSessionRemoved):", "return http.StatusInternalServerError"},
			sentinelMap: map[string]string{"ErrExecSessionRemoved": "http.StatusInternalServerError", "ErrPodRemoved": "http.StatusInternalServerError", "ErrVolumeRemoved": "http.StatusInternalServerError"},
		},
		// 97. containers/podman — libpod/define/errors.go:144 (mixed)
		{
			name: "PodmanErrorsPart10ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:144",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L144", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrDBClosed = errors.New("database connection already closed")
	// ErrDBBadConfig indicates that the database has a different schema or was created by a libpod with a different config
	ErrDBBadConfig = errors.New("database configuration mismatch")
	// ErrNSMismatch indicates that the requested pod or container is in a different namespace and cannot be accessed or modified.
	ErrNSMismatch = errors.New("target is in a different namespace")
	// ErrNotImplemented indicates that the requested functionality is not yet present
	ErrNotImplemented = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrDBClosed, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrDBClosed):", "return http.StatusConflict", "case errors.Is(err, ErrDBBadConfig):", "return http.StatusConflict", "case errors.Is(err, ErrNSMismatch):", "return http.StatusConflict", "case errors.Is(err, ErrNotImplemented):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrDBBadConfig": "http.StatusConflict", "ErrNSMismatch": "http.StatusConflict", "ErrNotImplemented": "http.StatusBadRequest"},
		},
		// 98. containers/podman — libpod/define/errors.go:159 (mixed)
		{
			name: "PodmanErrorsPart11ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:159",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L159", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrOSNotSupported = errors.New("no support for this OS yet")
	// ErrOCIRuntime indicates a generic error from the OCI runtime
	ErrOCIRuntime = errors.New("OCI runtime error")
	// ErrOCIRuntimePermissionDenied indicates the OCI runtime attempted to invoke a command that returned a permission denied error
	ErrOCIRuntimePermissionDenied = errors.New("OCI permission denied")
	// ErrOCIRuntimeNotFound indicates the OCI runtime attempted to invoke a command that was not found
	ErrOCIRuntimeNotFound = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrOSNotSupported, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrOSNotSupported):", "return http.StatusInternalServerError", "case errors.Is(err, ErrOCIRuntime):", "return http.StatusInternalServerError", "case errors.Is(err, ErrOCIRuntimePermissionDenied):", "return http.StatusForbidden", "case errors.Is(err, ErrOCIRuntimeNotFound):", "return http.StatusNotFound"},
			sentinelMap: map[string]string{"ErrOCIRuntime": "http.StatusInternalServerError", "ErrOCIRuntimeNotFound": "http.StatusNotFound", "ErrOCIRuntimePermissionDenied": "http.StatusForbidden"},
		},
		// 99. containers/podman — libpod/define/errors.go:174 (mixed)
		{
			name: "PodmanErrorsPart12ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:174",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L174", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrOCIRuntimeUnavailable = errors.New("OCI unavailable")
	// ErrConmonOutdated indicates the version of conmon found (whether via the configuration or $PATH) is out of date for the current podman version
	ErrConmonOutdated = errors.New("outdated conmon version")
	// ErrConmonDead indicates that the container's conmon process has been killed, preventing normal operation.
	ErrConmonDead = errors.New("conmon process killed")
	// ErrNetworkOnPodContainer indicates the user wishes to alter network attributes on a container in a pod.  This cannot be done as the infra container has all the network information
	ErrNetworkOnPodContainer = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrOCIRuntimeUnavailable, http.StatusInternalServerError),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrOCIRuntimeUnavailable):", "return http.StatusInternalServerError", "case errors.Is(err, ErrConmonOutdated):", "return http.StatusConflict", "case errors.Is(err, ErrConmonDead):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNetworkOnPodContainer):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrConmonDead": "http.StatusInternalServerError", "ErrConmonOutdated": "http.StatusConflict", "ErrNetworkOnPodContainer": "http.StatusBadRequest"},
		},
		// 100. containers/podman — libpod/define/errors.go:188 (mixed)
		{
			name: "PodmanErrorsPart13ToHTTPStatus", repo: "containers/podman", source: "libpod/define/errors.go:188",
			url: "https://github.com/podman-container-tools/podman/blob/main/libpod/define/errors.go#L188", evidenceLevel: "mixed", expectFailClosed: false,
			src: `package podman

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type typedErr struct{}

func (typedErr) Error() string { return "" }

var (
	ErrNetworkInUse = errors.New("network is being used")
	// ErrNetworkConnected indicates that the required operation failed because the container is already a network endpoint
	ErrNetworkConnected = errors.New("network is already connected")
	// ErrStoreNotInitialized indicates that the container storage was never initialized.
	ErrStoreNotInitialized = errors.New("the container storage was never initialized")
	// ErrNoNetwork indicates that a container has no net namespace, like network=none
	ErrNoNetwork = typedErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNetworkInUse, http.StatusConflict),
	)
}`,
			wantSubs:    []string{"case errors.Is(err, ErrNetworkInUse):", "return http.StatusConflict", "case errors.Is(err, ErrNetworkConnected):", "return http.StatusBadRequest", "case errors.Is(err, ErrStoreNotInitialized):", "return http.StatusInternalServerError", "case errors.Is(err, ErrNoNetwork):", "return http.StatusBadRequest"},
			sentinelMap: map[string]string{"ErrNetworkConnected": "http.StatusBadRequest", "ErrNoNetwork": "http.StatusBadRequest", "ErrStoreNotInitialized": "http.StatusInternalServerError"},
		},
	}
}

func TestHandleManyExtraOffline(t *testing.T) {
	cases := buildHandleRealWorldExtra()
	if len(cases) != 93 {
		t.Fatalf("expected 93 extra handle cases (100 total with base 7), got %d", len(cases))
	}
	for _, tc := range cases {
		dec := &mockDecider{
			fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
				for name, status := range tc.sentinelMap {
					if strings.Contains(state, "Error sentinel "+name+" ") {
						return decision.ChoiceResult{Selected: status, Confidence: 0.95}, nil
					}
				}
				t.Fatalf("%s unexpected sentinel prompt: %s", tc.name, state)
				return decision.ChoiceResult{}, nil
			},
		}
		res, err := transpile.File(context.Background(), tc.name+".go", []byte(tc.src), transpile.Options{Decider: dec})
		if tc.expectFailClosed {
			if err == nil || !strings.Contains(err.Error(), "no evidence") {
				t.Fatalf("%s expected zero-evidence fail-closed, got: %v", tc.name, err)
			}
			if dec.calls.Load() != 0 {
				t.Fatalf("%s should fail closed before calling model (calls=%d)", tc.name, dec.calls.Load())
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s failed offline transpile: %v", tc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("%s made 0 model calls; expected non-deterministic sentinel classification", tc.name)
		}
		got := string(res.GoSource)
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				t.Fatalf("%s missing %q in emitted Go:\n%s", tc.name, sub, got)
			}
		}
	}
}

func TestLiveHandleMany100(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live 100-case decide.Error benchmark")
	}
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	byLevel := make(map[string][3]int) // [pass, fail_closed, wrong]
	pass, fc, wrong := 0, 0, 0
	for _, tc := range buildHandleRealWorldExtra() {
		res, err := transpile.File(ctx, tc.name+".go", []byte(tc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		stats := byLevel[tc.evidenceLevel]
		if err != nil {
			fc++
			stats[1]++
		} else if !tc.expectFailClosed && matchesAll(string(res.GoSource), tc.wantSubs) {
			pass++
			stats[0]++
		} else {
			wrong++
			stats[2]++
			t.Logf("[WRONG] [%s] %s (%s)", tc.evidenceLevel, tc.name, tc.repo)
		}
		byLevel[tc.evidenceLevel] = stats
	}
	t.Logf("LIVE HANDLE.MANY EXTRA (93) SUMMARY: pass=%d fail_closed=%d wrong=%d", pass, fc, wrong)
	for lvl, s := range byLevel {
		t.Logf("  %-14s pass=%d fail_closed=%d wrong=%d", lvl, s[0], s[1], s[2])
	}
}
