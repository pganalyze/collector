package logs_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/guregu/null"
	"github.com/kylelemons/godebug/pretty"
	"github.com/pganalyze/collector/logs"
	"github.com/pganalyze/collector/output/pganalyze_collector"
	"github.com/pganalyze/collector/state"
)

type testpair struct {
	logLinesIn  []state.LogLine
	logLinesOut []state.LogLine
	samplesOut  []state.PostgresQuerySample
}

var tests = []testpair{
	// Statement duration
	{
		[]state.LogLine{{
			Content:  "duration: 3205.800 ms  execute a2: SELECT \"servers\".* FROM \"servers\" WHERE \"servers\".\"id\" = 1 LIMIT 2\n",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Query:              "SELECT \"servers\".* FROM \"servers\" WHERE \"servers\".\"id\" = 1 LIMIT 2",
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 35,
				ByteEnd:   101,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:     "SELECT \"servers\".* FROM \"servers\" WHERE \"servers\".\"id\" = 1 LIMIT 2",
			RuntimeMs: 3205.8,
		}},
	},
	{
		[]state.LogLine{{
			Content:  "duration: 4079.697 ms  execute <unnamed>: \nSELECT * FROM x WHERE y = $1 LIMIT $2",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "parameters: $1 = 'o''clock', $2 = '1'",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Query:              "SELECT * FROM x WHERE y = $1 LIMIT $2",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 43,
				ByteEnd:   80,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 18,
				ByteEnd:   26,
				Kind:      state.StatementParameterLogSecret,
			}, {
				ByteStart: 35,
				ByteEnd:   36,
				Kind:      state.StatementParameterLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:     "SELECT * FROM x WHERE y = $1 LIMIT $2",
			RuntimeMs: 4079.697,
			Parameters: []null.String{
				null.StringFrom("o''clock"),
				null.StringFrom("1"),
			},
		}},
	},
	{
		[]state.LogLine{{
			Content:  "duration: 4079.697 ms  execute <unnamed>: \nSELECT * FROM x WHERE y = $1 LIMIT $2",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "Parameters: $1 = 'o''clock', $2 = '1'",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Query:              "SELECT * FROM x WHERE y = $1 LIMIT $2",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 43,
				ByteEnd:   80,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 18,
				ByteEnd:   26,
				Kind:      state.StatementParameterLogSecret,
			}, {
				ByteStart: 35,
				ByteEnd:   36,
				Kind:      state.StatementParameterLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:     "SELECT * FROM x WHERE y = $1 LIMIT $2",
			RuntimeMs: 4079.697,
			Parameters: []null.String{
				null.StringFrom("o''clock"),
				null.StringFrom("1"),
			},
		}},
	},
	{
		[]state.LogLine{{
			Content:  "duration: 4079.697 ms  execute <unnamed>: \nSELECT * FROM x WHERE y = $1 AND z = $2 LIMIT $3",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "parameters: $1 = 'long string', $2 = NULL, $3 = '10'",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Query:              "SELECT * FROM x WHERE y = $1 AND z = $2 LIMIT $3",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 43,
				ByteEnd:   91,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 18,
				ByteEnd:   29,
				Kind:      state.StatementParameterLogSecret,
			}, {
				ByteStart: 37,
				ByteEnd:   41,
				Kind:      state.StatementParameterLogSecret,
			}, {
				ByteStart: 49,
				ByteEnd:   51,
				Kind:      state.StatementParameterLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:     "SELECT * FROM x WHERE y = $1 AND z = $2 LIMIT $3",
			RuntimeMs: 4079.697,
			Parameters: []null.String{
				null.StringFrom("long string"),
				null.NewString("", false),
				null.StringFrom("10"),
			},
		}},
	},
	{
		[]state.LogLine{{
			Content:  "duration: 3205.800 ms  execute a2: SELECT ...[Your log message was truncated]",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			Details:            map[string]interface{}{"truncated": true},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 35,
				ByteEnd:   77,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "duration: 123.500 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "duration: 3205.800 ms  execute a2: CREATE ROLE postgres PASSWORD 'xyz'\n",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Query:              "CREATE ROLE postgres PASSWORD 'xyz'",
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_DURATION,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{
				{
					ByteStart: 35,
					ByteEnd:   70,
					Kind:      state.StatementTextLogSecret,
				},
				{
					ByteStart: 35,
					ByteEnd:   70,
					Kind:      state.CredentialLogSecret,
				},
			},
		}},
		[]state.PostgresQuerySample{{
			Query:     "CREATE ROLE postgres PASSWORD 'xyz'",
			RuntimeMs: 3205.8,
		}},
	},
	// Statement log
	{
		[]state.LogLine{{
			Content:  "execute <unnamed>: SELECT $1, $2",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "parameters: $1 = '1', $2 = 't'",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_LOG,
			UUID:               uuid.UUID{1},
			Query:              "SELECT $1, $2",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 19,
				ByteEnd:   32,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 18,
				ByteEnd:   19,
				Kind:      state.StatementParameterLogSecret,
			}, {
				ByteStart: 28,
				ByteEnd:   29,
				Kind:      state.StatementParameterLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "statement: EXECUTE x(1);",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "prepare: PREPARE x AS SELECT $1;",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_LOG,
			UUID:               uuid.UUID{1},
			Query:              "EXECUTE x(1);",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 11,
				ByteEnd:   24,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 9,
				ByteEnd:   32,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	// Connects/Disconnects
	{
		[]state.LogLine{{
			Content: "connection received: host=172.30.0.165 port=56902",
		}, {
			Content: "connection received: host=ec2-102-13-140-150.compute-1.amazonaws.com port=12345",
		}, {
			Content: "connection received: host=[local]",
		}, {
			Content: "connection authorized: user=myuser database=mydb SSL enabled (protocol=TLSv1.2, cipher=ECDHE-RSA-AES256-GCM-SHA384, compression=off)",
		}, {
			Content: "connection authorized: user=myuser database=myuser application_name=puma: cluster worker 2: 44125 [myapp]",
		}, {
			Content: "connection authorized: user=my-user database=mydb application_name=psql SSL enabled (protocol=TLSv1.3, cipher=TLS_AES_256_GCM_SHA384, bits=256)",
		}, {
			Content: "connection authorized: user=myuser database=mydb application_name=psql SSL enabled (protocol=TLSv1.2, cipher=ECDHE-RSA-AES256-GCM-SHA384, bits=256, compression=off)",
		}, {
			Content: "connection authorized: user=myuser database=mydb GSS (authenticated=yes, encrypted=yes, delegated_credentials=no, principal=myuser@EXAMPLE.COM)",
		}, {
			Content: `connection authenticated: identity="myuser" method=scram-sha-256 (/etc/postgresql/pg_hba.conf:5)`,
		}, {
			Content: "pg_hba.conf rejects connection for host \"172.1.0.1\", user \"myuser\", database \"mydb\", SSL on",
		}, {
			Content:  "no pg_hba.conf entry for host \"8.8.8.8\", user \"postgres\", database \"postgres\", SSL off",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}, {
			Content:  "password authentication failed for user \"postgres\"",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Connection matched pg_hba.conf line 4: \"hostssl postgres        postgres        0.0.0.0/0               md5\"",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "password authentication failed for user \"special\"",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
			UUID:     uuid.UUID{2},
		}, {
			Content:  "Role \"special\" does not exist. Connection matched pg_hba.conf line 67: \"hostnossl all all all md5\"",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "database \"template0\" is not currently accepting connections",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}, {
			Content:  "role \"abc\" is not permitted to log in",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}, {
			Content:  "could not connect to Ident server at address \"127.0.0.1\", port 113: Connection refused",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "Ident authentication failed for user \"postgres\"",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}, {
			Content: "disconnection: session time: 1:53:01.198 user=myuser database=mydb host=172.30.0.165 port=56902",
		}, {
			Content: "disconnection: session time: 0:00:00.199 user=user database=db host=ec2-102-13-140-150.compute-1.amazonaws.com port=12345",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_RECEIVED,
			Details: map[string]interface{}{
				"host": "172.30.0.165",
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_RECEIVED,
			Details: map[string]interface{}{
				"host": "ec2-102-13-140-150.compute-1.amazonaws.com",
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_RECEIVED,
			Details: map[string]interface{}{
				"host": "[local]",
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_AUTHORIZED,
			Details: map[string]interface{}{
				"ssl_protocol": "TLSv1.2",
			},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_AUTHORIZED,
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_AUTHORIZED,
			Details: map[string]interface{}{
				"ssl_protocol": "TLSv1.3",
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CONNECTION_AUTHORIZED,
			Details: map[string]interface{}{
				"ssl_protocol": "TLSv1.2",
			},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_AUTHORIZED,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 48,
				ByteEnd:   143,
				Kind:      state.UnidentifiedLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_AUTHENTICATED,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 40,
				ByteEnd:   107,
				Kind:      state.OpsLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			UUID:               uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 72,
				ByteEnd:   97,
				Kind:      state.OpsLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_REJECTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_DISCONNECTED,
			Details:            map[string]interface{}{"session_time_secs": 6781.198},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_DISCONNECTED,
			Details:            map[string]interface{}{"session_time_secs": 0.199},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "incomplete startup packet",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_CLIENT_FAILED_TO_CONNECT,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "unexpected EOF on client connection with an open transaction",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST_OPEN_TX,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "could not receive data from client: Connection reset by peer",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "could not send data to client: Broken pipe",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "terminating connection because protocol synchronization was lost",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "connection to client lost",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "unexpected EOF on client connection",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_LOST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "terminating connection due to administrator command",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_TERMINATED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{ // 19+ adds the signal sender
		[]state.LogLine{{
			Content:  "terminating connection due to administrator command",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Signal sent by PID 12345, UID 1000.\n",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_CONNECTION_TERMINATED,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "remaining connection slots are reserved for non-replication superuser connections",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_OUT_OF_CONNECTIONS,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "sorry, too many clients already",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_OUT_OF_CONNECTIONS,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "too many connections for role \"postgres\"",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_TOO_MANY_CONNECTIONS_ROLE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "too many connections for database \"postgres\"",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_TOO_MANY_CONNECTIONS_DATABASE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "could not accept SSL connection: EOF detected",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "could not accept SSL connection: Connection reset by peer",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_COULD_NOT_ACCEPT_SSL_CONNECTION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_COULD_NOT_ACCEPT_SSL_CONNECTION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "unsupported frontend protocol 65363.12345: server supports 1.0 to 3.0",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			Classification:     pganalyze_collector.LogLineInformation_PROTOCOL_ERROR_UNSUPPORTED_VERSION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "incomplete message from client",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "COPY \"abc\" (\"x\") FROM STDIN BINARY",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}, {
			Content:  "COPY abc, line 1234, column x",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_PROTOCOL_ERROR_INCOMPLETE_MESSAGE,
			Query:              "COPY \"abc\" (\"x\") FROM STDIN BINARY",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 34,
				Kind:    state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Checkpoints
	{
		[]state.LogLine{{
			Content: "checkpoint starting: xlog",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_CHECKPOINT_STARTING,
			Details:            map[string]interface{}{"reason": "xlog"},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "checkpoint complete: wrote 111906 buffers (10.9%); 0 WAL file(s) added, 22 removed, 29 recycled; write=215.895 s, sync=0.014 s, total=216.130 s; sync files=94, longest=0.014 s, average=0.000 s; distance=850730 kB, estimate=910977 kB",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 10.9, "write_secs": 215.895, "sync_secs": 0.014,
				"total_secs": 216.130, "longest_secs": 0.014, "average_secs": 0.0,
				"bufs_written": 111906, "segs_added": 0, "segs_removed": 22, "segs_recycled": 29,
				"sync_rels": 94, "distance_kb": 850730, "estimate_kb": 910977,
				"lsn": "", "redo_lsn": "", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{ // Pre 10 syntax (WAL instead of transaction files)
		[]state.LogLine{{
			Content: "checkpoint complete: wrote 111906 buffers (10.9%); 0 transaction log file(s) added, 22 removed, 29 recycled; write=215.895 s, sync=0.014 s, total=216.130 s; sync files=94, longest=0.014 s, average=0.000 s; distance=850730 kB, estimate=910977 kB",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 10.9, "write_secs": 215.895, "sync_secs": 0.014,
				"total_secs": 216.130, "longest_secs": 0.014, "average_secs": 0.0,
				"bufs_written": 111906, "segs_added": 0, "segs_removed": 22, "segs_recycled": 29,
				"sync_rels": 94, "distance_kb": 850730, "estimate_kb": 910977,
				"lsn": "", "redo_lsn": "", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{ // 18+ syntax
		[]state.LogLine{{
			Content: "checkpoint complete: wrote 3 buffers (0.0%), wrote 0 SLRU buffers; 0 WAL file(s) added, 0 removed, 0 recycled; write=0.302 s, sync=0.015 s, total=0.353 s; sync files=2, longest=0.015 s, average=0.008 s; distance=22 kB, estimate=832327 kB; lsn=1/D72C34D0, redo lsn=1/D72C3478",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 0, "write_secs": 0.302, "sync_secs": 0.015,
				"total_secs": 0.353, "longest_secs": 0.015, "average_secs": 0.008,
				"bufs_written": 3, "segs_added": 0, "segs_removed": 0, "segs_recycled": 0,
				"sync_rels": 2, "distance_kb": 22, "estimate_kb": 832327,
				"lsn": "1/D72C34D0", "redo_lsn": "1/D72C3478", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{ // 19+ syntax: checkpoint options are included
		[]state.LogLine{{
			Content: "checkpoint complete: fast wait: wrote 3 buffers (0.0%), wrote 0 SLRU buffers; 0 WAL file(s) added, 0 removed, 0 recycled; write=0.302 s, sync=0.015 s, total=0.353 s; sync files=2, longest=0.015 s, average=0.008 s; distance=22 kB, estimate=832327 kB; lsn=1/D72C34D0, redo lsn=1/0D72C378",
		}, {
			Content: "checkpoint complete:: wrote 3 buffers (0.0%), wrote 0 SLRU buffers; 0 WAL file(s) added, 0 removed, 0 recycled; write=0.302 s, sync=0.015 s, total=0.353 s; sync files=2, longest=0.015 s, average=0.008 s; distance=22 kB, estimate=832327 kB; lsn=1/D72C34D0, redo lsn=1/0D72C378",
		}, {
			Content: "restartpoint complete: time: wrote 3 buffers (0.0%), wrote 0 SLRU buffers; 0 WAL file(s) added, 0 removed, 0 recycled; write=0.302 s, sync=0.015 s, total=0.353 s; sync files=2, longest=0.015 s, average=0.008 s; distance=22 kB, estimate=832327 kB; lsn=1/D72C34D0, redo lsn=1/0D72C378",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 0, "write_secs": 0.302, "sync_secs": 0.015,
				"total_secs": 0.353, "longest_secs": 0.015, "average_secs": 0.008,
				"bufs_written": 3, "segs_added": 0, "segs_removed": 0, "segs_recycled": 0,
				"sync_rels": 2, "distance_kb": 22, "estimate_kb": 832327,
				"lsn": "1/D72C34D0", "redo_lsn": "1/0D72C378", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 0, "write_secs": 0.302, "sync_secs": 0.015,
				"total_secs": 0.353, "longest_secs": 0.015, "average_secs": 0.008,
				"bufs_written": 3, "segs_added": 0, "segs_removed": 0, "segs_recycled": 0,
				"sync_rels": 2, "distance_kb": 22, "estimate_kb": 832327,
				"lsn": "1/D72C34D0", "redo_lsn": "1/0D72C378", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_RESTARTPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 0, "write_secs": 0.302, "sync_secs": 0.015,
				"total_secs": 0.353, "longest_secs": 0.015, "average_secs": 0.008,
				"bufs_written": 3, "segs_added": 0, "segs_removed": 0, "segs_recycled": 0,
				"sync_rels": 2, "distance_kb": 22, "estimate_kb": 832327,
				"lsn": "1/D72C34D0", "redo_lsn": "1/0D72C378", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "checkpoints are occurring too frequently (18 seconds apart)",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Consider increasing the configuration parameter \"max_wal_size\".",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_CHECKPOINT_TOO_FREQUENT,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Details: map[string]interface{}{
				"elapsed_secs": 18,
			},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "restartpoint starting: shutdown immediate",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_RESTARTPOINT_STARTING,
			Details:            map[string]interface{}{"reason": "shutdown immediate"},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: "restartpoint complete: wrote 693 buffers (0.1%); 0 transaction log file(s) added, 0 removed, 5 recycled; write=0.015 s, sync=0.240 s, total=0.288 s; sync files=74, longest=0.024 s, average=0.003 s; distance=81503 kB, estimate=81503 kB",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_RESTARTPOINT_COMPLETE,
			Details: map[string]interface{}{
				"bufs_written_pct": 0.1, "write_secs": 0.015, "sync_secs": 0.240,
				"total_secs": 0.288, "longest_secs": 0.024, "average_secs": 0.003,
				"bufs_written": 693, "segs_added": 0, "segs_removed": 0, "segs_recycled": 5,
				"sync_rels": 74, "distance_kb": 81503, "estimate_kb": 81503,
				"lsn": "", "redo_lsn": "", "slru_buffers": 0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "recovery restart point at 4E8/9B13FBB0",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "last completed transaction was at log time 2017-05-05 20:17:06.511443+00",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_RESTARTPOINT_AT,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "recovery restart point at 4E8/9B13FBB0",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Last completed transaction was at log time 2017-05-05 20:17:06.511443+00.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_RESTARTPOINT_AT,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// WAL/Archiving
	{
		[]state.LogLine{{
			Content: "invalid record length at 4E8/9E0979A8",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_WAL_INVALID_RECORD_LENGTH,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "redo starts at 4E8/9B13FBB0",
		}, {
			Content: "redo is not required",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_WAL_REDO,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_WAL_REDO,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "redo starts at 25DFA/2B000098",
		}, {
			Content: "invalid record length at 25DFA/2B000548: wanted 24, got 0",
		}, {
			Content: "redo done at 25DFA/2B000500",
		}, {
			Content: "last completed transaction was at log time 2018-03-12 02:09:12.585354+00",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_WAL_REDO,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_WAL_INVALID_RECORD_LENGTH,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_WAL_REDO,
			ReviewedForSecrets: true,
		}, {
			Classification: pganalyze_collector.LogLineInformation_WAL_REDO,
			Details: map[string]interface{}{
				"last_transaction": "2018-03-12 02:09:12.585354+00",
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "archive command failed with exit code 1",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "The failed archive command was: /etc/rds/dbbin/pgscripts/rds_wal_archive pg_xlog/0000000100025DFA00000023",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_WAL_ARCHIVE_COMMAND_FAILED,
			UUID:           uuid.UUID{1},
			Details: map[string]interface{}{
				"exit_code": 1,
			},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 32,
				ByteEnd:   105,
				Kind:      state.OpsLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "archive command was terminated by signal 6: Abort trap",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "The failed archive command was: /usr/local/bin/envdir /usr/local/etc/wal-e.d/env /usr/local/bin/wal-e wal-push pg_xlog/000000040000023B000000CC",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "archiver process (PID 5886) exited with exit code 1",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_FATAL,
			Classification: pganalyze_collector.LogLineInformation_WAL_ARCHIVE_COMMAND_FAILED,
			UUID:           uuid.UUID{1},
			Details: map[string]interface{}{
				"signal": 6,
			},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 32,
				ByteEnd:   143,
				Kind:      state.OpsLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_WAL_ARCHIVE_COMMAND_FAILED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "pg_stop_backup complete, all required WAL segments have been archived",
			LogLevel: pganalyze_collector.LogLineInformation_NOTICE,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_WAL_BASE_BACKUP_COMPLETE,
			LogLevel:           pganalyze_collector.LogLineInformation_NOTICE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Lock waits
	{
		[]state.LogLine{{
			Content:  "process 583 acquired AccessExclusiveLock on relation 185044 of database 16384 after 2175.443 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "ALTER TABLE x ADD COLUMN y text;",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_LOCK_ACQUIRED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Query:          "ALTER TABLE x ADD COLUMN y text;",
			Details: map[string]interface{}{
				"after_ms":  2175.443,
				"lock_mode": "AccessExclusiveLock",
				"lock_type": "relation",
			},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 32,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "process 25307 acquired ExclusiveLock on tuple (106,38) of relation 16421 of database 16385 after 1129279.295 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_LOCK_ACQUIRED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Details: map[string]interface{}{
				"after_ms":  1129279.295,
				"lock_mode": "ExclusiveLock",
				"lock_type": "tuple",
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "process 21813 acquired ExclusiveLock on extension of relation 419652 of database 16400 after 1003.994 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_LOCK_ACQUIRED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Details: map[string]interface{}{
				"after_ms":  1003.994,
				"lock_mode": "ExclusiveLock",
				"lock_type": "extension",
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "process 2078 still waiting for ShareLock on transaction 1045207414 after 1000.100 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Process holding the lock: 583. Wait queue: 2078, 456",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "INSERT INTO x (y) VALUES (1)",
			LogLevel: pganalyze_collector.LogLineInformation_QUERY,
		}, {
			Content:  "PL/pgSQL function insert_helper(text) line 5 at EXECUTE statement",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "SELECT insert_helper($1)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_LOCK_WAITING,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Query:          "SELECT insert_helper($1)",
			Details: map[string]interface{}{
				"lock_holders": []int64{583},
				"lock_waiters": []int64{2078, 456},
				"after_ms":     1000.1,
				"lock_mode":    "ShareLock",
				"lock_type":    "transactionid",
			},
			RelatedPids:        []int32{583, 2078, 456},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_QUERY,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 28,
				Kind:    state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 24,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{ // 19+ adds the lock that was waited for as context
		[]state.LogLine{{
			Content:  "canceling statement due to lock timeout",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "waiting for ShareLock on virtual transaction 3/1234\n",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "canceling statement due to lock timeout",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{2},
		}, {
			Content:  "waiting for AccessShareLock on pg_database.datfrozenxid of database 5\n",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_LOCK_TIMEOUT,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_LOCK_TIMEOUT,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			UUID:               uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling statement due to lock timeout",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "while updating tuple (24,41) in relation \"mytable\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "UPDATE mytable SET y = 2 WHERE x = 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_LOCK_TIMEOUT,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Query:              "UPDATE mytable SET y = 2 WHERE x = 1",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 36,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "process 2078 avoided deadlock for AccessExclusiveLock on relation 999 by rearranging queue order after 123.456 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Processes holding the lock: 583, 123. Wait queue: 2078",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_LOCK_DEADLOCK_AVOIDED,
			Details: map[string]interface{}{
				"lock_holders": []int64{583, 123},
				"lock_waiters": []int64{2078},
				"after_ms":     123.456,
				"lock_mode":    "AccessExclusiveLock",
				"lock_type":    "relation",
			},
			RelatedPids:        []int32{583, 123, 2078},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "process 123 detected deadlock while waiting for AccessExclusiveLock on extension of relation 666 of database 123 after 456.000 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_LOCK_DEADLOCK_DETECTED,
			Details: map[string]interface{}{
				"lock_mode": "AccessExclusiveLock",
				"lock_type": "extend",
				"after_ms":  456.0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "deadlock detected",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content: "Process 9788 waits for ShareLock on transaction 1035; blocked by process 91." +
				"\nProcess 91 waits for ShareLock on transaction 1045; blocked by process 98.\n" +
				"\nProcess 98: INSERT INTO x (id, name, email) VALUES (1, 'ABC', 'abc@example.com') ON CONFLICT(email) DO UPDATE SET name = excluded.name, /* truncated */" +
				"\nProcess 91: INSERT INTO x (id, name, email) VALUES (1, 'ABC', 'abc@example.com') ON CONFLICT(email) DO UPDATE SET name = excluded.name, /* truncated */",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "See server log for query details.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "while inserting index tuple (1,42) in relation \"x\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "INSERT INTO x (id, name, email) VALUES (1, 'ABC', 'abc@example.com') ON CONFLICT(email) DO UPDATE SET name = excluded.name RETURNING id",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_LOCK_DEADLOCK_DETECTED,
			Query:              "INSERT INTO x (id, name, email) VALUES (1, 'ABC', 'abc@example.com') ON CONFLICT(email) DO UPDATE SET name = excluded.name RETURNING id",
			UUID:               uuid.UUID{1},
			RelatedPids:        []int32{9788, 91, 98, 91},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 165,
				ByteEnd:   304,
				Kind:      state.StatementTextLogSecret,
			}, {
				ByteStart: 317,
				ByteEnd:   456,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 135,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "process 663 still waiting for ShareLock on virtual transaction 2/7 after 1000.123 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_LOCK_WAITING,
			Details: map[string]interface{}{
				"lock_mode": "ShareLock",
				"lock_type": "virtualxid",
				"after_ms":  1000.123,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "process 663 still waiting for ExclusiveLock on advisory lock [233136,1,2,2] after 1000.365 ms",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Process holding the lock: 660. Wait queue: 663.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT pg_advisory_lock(1, 2);",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_LOCK_WAITING,
			Details: map[string]interface{}{
				"lock_mode":    "ExclusiveLock",
				"lock_type":    "advisory",
				"lock_holders": []int64{660},
				"lock_waiters": []int64{663},
				"after_ms":     1000.365,
			},
			RelatedPids:        []int32{660, 663},
			Query:              "SELECT pg_advisory_lock(1, 2);",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 30,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	// Maintenance
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "automatic vacuum of table \"dbname.schemaname.tablename\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			Database:           "dbname",
			SchemaName:         "schemaname",
			RelationName:       "tablename",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "automatic analyze of table \"dbname.schemaname.tablename\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			Database:           "dbname",
			SchemaName:         "schemaname",
			RelationName:       "tablename",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "while scanning block 123 of relation \"public.mytable\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			SchemaName:         "public",
			RelationName:       "mytable",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "while scanning block 123 of relation \"public.mytable\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			SchemaName:         "public",
			RelationName:       "mytable",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "while cleaning up index \"myindex\" of relation \"public.mytable\"",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			SchemaName:         "public",
			RelationName:       "mytable",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "canceling autovacuum task",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "while truncating relation \"public.mytable\" to 0 blocks",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_CANCEL,
			UUID:               uuid.UUID{1},
			SchemaName:         "public",
			RelationName:       "mytable",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "database \"template1\" must be vacuumed within 938860 transactions",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "To avoid a database shutdown, execute a full-database VACUUM in \"template1\".\nYou might also need to commit or roll back old prepared transactions.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_WARNING,
			Classification: pganalyze_collector.LogLineInformation_TXID_WRAPAROUND_WARNING,
			Details: map[string]interface{}{
				"database_name":  "template1",
				"remaining_xids": 938860,
			},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "database with OID 10 must be vacuumed within 100 transactions",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_TXID_WRAPAROUND_WARNING,
			Details: map[string]interface{}{
				"database_oid":   10,
				"remaining_xids": 100,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "database is not accepting commands to avoid wraparound data loss in database \"mydb\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Stop the postmaster and use a standalone backend to vacuum that database. You might also need to commit or roll back old prepared transactions.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_TXID_WRAPAROUND_ERROR,
			LogLevel:       pganalyze_collector.LogLineInformation_ERROR,
			Details: map[string]interface{}{
				"database_name": "mydb",
			},
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "database is not accepting commands to avoid wraparound data loss in database with OID 16384",
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_TXID_WRAPAROUND_ERROR,
			Details: map[string]interface{}{
				"database_oid": 16384,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "autovacuum launcher started",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_LAUNCHER_STARTED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "autovacuum launcher shutting down",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_LAUNCHER_SHUTTING_DOWN,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "terminating autovacuum process due to administrator command",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_AUTOVACUUM_LAUNCHER_SHUTTING_DOWN,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic vacuum of table \"mydb.public.vac_test\": index scans: 1" +
				"\n pages: 0 removed, 1 remain, 0 skipped due to pins, 0 skipped frozen" +
				"\n tuples: 3 removed, 6 remain, 0 are dead but not yet removable" +
				"\n buffer usage: 70 hits, 4 misses, 4 dirtied" +
				"\n avg read rate: 62.877 MB/s, avg write rate: 62.877 MB/s" +
				"\n system usage: CPU 0.00s/0.00u sec elapsed 0.00 sec",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "public",
			RelationName:   "vac_test",
			Details: map[string]interface{}{
				"aggressive":          false,
				"num_index_scans":     1,
				"pages_removed":       0,
				"rel_pages":           1,
				"pinskipped_pages":    0,
				"frozenskipped_pages": 0,
				"tuples_deleted":      3,
				"new_rel_tuples":      6,
				"new_dead_tuples":     0,
				"vacuum_page_hit":     70,
				"vacuum_page_miss":    4,
				"vacuum_page_dirty":   4,
				"read_rate_mb":        62.877,
				"write_rate_mb":       62.877,
				"rusage_kernel":       0,
				"rusage_user":         0,
				"elapsed_secs":        0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic vacuum of table \"demo_pgbench.public.pgbench_tellers\": index scans: 0" +
				" pages: 0 removed, 839 remain, 0 skipped due to pins, 705 skipped frozen" +
				"	tuples: 1849 removed, 2556 remain, 5 are dead but not yet removable, oldest xmin: 448424944" +
				"	buffer usage: 569 hits, 1 misses, 0 dirtied" +
				"	avg read rate: 0.064 MB/s, avg write rate: 0.000 MB/s" +
				"	system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.12 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "demo_pgbench",
			SchemaName:     "public",
			RelationName:   "pgbench_tellers",
			Details: map[string]interface{}{
				"aggressive":          false,
				"num_index_scans":     0,
				"pages_removed":       0,
				"rel_pages":           839,
				"pinskipped_pages":    0,
				"frozenskipped_pages": 705,
				"tuples_deleted":      1849,
				"new_rel_tuples":      2556,
				"new_dead_tuples":     5,
				"oldest_xmin":         448424944,
				"vacuum_page_hit":     569,
				"vacuum_page_miss":    1,
				"vacuum_page_dirty":   0,
				"read_rate_mb":        0.064,
				"write_rate_mb":       0.000,
				"rusage_kernel":       0.00,
				"rusage_user":         0.00,
				"elapsed_secs":        0.12,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic vacuum of table \"mydb.myschema.mytable\": index scans: 0\n" +
				"	pages: 0 removed, 14761 remain, 0 skipped due to pins, 12461 skipped frozen\n" +
				"	tuples: 0 removed, 122038 remain, 14433 are dead but not yet removable, oldest xmin: 538040633\n" +
				"	index scan bypassed: 255 pages from table (1.73% of total) have 661 dead item identifiers\n" +
				"	I/O timings: read: 0.000 ms, write: 0.000 ms\n" +
				"	avg read rate: 0.000 MB/s, avg write rate: 0.000 MB/s\n" +
				"	buffer usage: 4420 hits, 0 misses, 0 dirtied\n" +
				"	WAL usage: 1 records, 0 full page images, 245 bytes\n" +
				"	system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.01 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               false,
				"anti_wraparound":          false,
				"num_index_scans":          0,
				"pages_removed":            0,
				"rel_pages":                14761,
				"pinskipped_pages":         0,
				"frozenskipped_pages":      12461,
				"tuples_deleted":           0,
				"new_rel_tuples":           122038,
				"new_dead_tuples":          14433,
				"oldest_xmin":              538040633,
				"lpdead_index_scan":        "bypassed",
				"lpdead_item_pages":        255,
				"lpdead_item_page_percent": 1.73,
				"lpdead_items":             661,
				"blk_read_time":            0,
				"blk_write_time":           0,
				"read_rate_mb":             0,
				"write_rate_mb":            0,
				"vacuum_page_hit":          4420,
				"vacuum_page_miss":         0,
				"vacuum_page_dirty":        0,
				"wal_records":              1,
				"wal_fpi":                  0,
				"wal_bytes":                245,
				"rusage_kernel":            0.00,
				"rusage_user":              0.00,
				"elapsed_secs":             0.01,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic aggressive vacuum to prevent wraparound of table \"mydb.myschema.mytable\": index scans: 0\n" +
				"	pages: 0 removed, 241245 remain, 0 skipped due to pins, 241244 skipped frozen\n" +
				"	tuples: 0 removed, 17418745 remain, 0 are dead but not yet removable, oldest xmin: 538040633\n" +
				"	index scan not needed: 3 pages from table (0.01% of total) had 0 dead item identifiers removed\n" +
				"	I/O timings: read: 10.540 ms, write: 0.000 ms\n" +
				"	avg read rate: 38.748 MB/s, avg write rate: 0.538 MB/s\n" +
				"	buffer usage: 50 hits, 72 misses, 1 dirtied\n" +
				"	WAL usage: 1 records, 1 full page images, 2147 bytes\n" +
				"	system usage: CPU: user: 1.23 s, system: 4.56 s, elapsed: 0.01 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               true,
				"anti_wraparound":          true,
				"num_index_scans":          0,
				"pages_removed":            0,
				"rel_pages":                241245,
				"pinskipped_pages":         0,
				"frozenskipped_pages":      241244,
				"tuples_deleted":           0,
				"new_rel_tuples":           17418745,
				"new_dead_tuples":          0,
				"oldest_xmin":              538040633,
				"lpdead_index_scan":        "not needed",
				"lpdead_item_pages":        3,
				"lpdead_item_page_percent": 0.01,
				"lpdead_items":             0,
				"blk_read_time":            10.54,
				"blk_write_time":           0,
				"read_rate_mb":             38.748,
				"write_rate_mb":            0.538,
				"vacuum_page_hit":          50,
				"vacuum_page_miss":         72,
				"vacuum_page_dirty":        1,
				"wal_records":              1,
				"wal_fpi":                  1,
				"wal_bytes":                2147,
				"rusage_user":              1.23,
				"rusage_kernel":            4.56,
				"elapsed_secs":             0.01,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic vacuum to prevent wraparound of table \"mydb.myschema.mytable\": index scans: 0\n" +
				"	pages: 0 removed, 241245 remain, 0 skipped due to pins, 241244 skipped frozen\n" +
				"	tuples: 0 removed, 17418745 remain, 0 are dead but not yet removable, oldest xmin: 538040633\n" +
				"	index scan not needed: 3 pages from table (0.01% of total) had 0 dead item identifiers removed\n" +
				"	I/O timings: read: 10.540 ms, write: 0.000 ms\n" +
				"	avg read rate: 38.748 MB/s, avg write rate: 0.538 MB/s\n" +
				"	buffer usage: 50 hits, 72 misses, 1 dirtied\n" +
				"	WAL usage: 1 records, 1 full page images, 2147 bytes\n" +
				"	system usage: CPU: user: 1.23 s, system: 4.56 s, elapsed: 0.01 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               false,
				"anti_wraparound":          true,
				"num_index_scans":          0,
				"pages_removed":            0,
				"rel_pages":                241245,
				"pinskipped_pages":         0,
				"frozenskipped_pages":      241244,
				"tuples_deleted":           0,
				"new_rel_tuples":           17418745,
				"new_dead_tuples":          0,
				"oldest_xmin":              538040633,
				"lpdead_index_scan":        "not needed",
				"lpdead_item_pages":        3,
				"lpdead_item_page_percent": 0.01,
				"lpdead_items":             0,
				"blk_read_time":            10.54,
				"blk_write_time":           0,
				"read_rate_mb":             38.748,
				"write_rate_mb":            0.538,
				"vacuum_page_hit":          50,
				"vacuum_page_miss":         72,
				"vacuum_page_dirty":        1,
				"wal_records":              1,
				"wal_fpi":                  1,
				"wal_bytes":                2147,
				"rusage_user":              1.23,
				"rusage_kernel":            4.56,
				"elapsed_secs":             0.01,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic aggressive vacuum to prevent wraparound of table \"mydb.myschema.mytable\": index scans: 1\n" +
				"	pages: 8141555 removed, 4783594 remain, 0 skipped due to pins, 10478504 skipped frozen\n" +
				"	tuples: 2153407 removed, 44326634 remain, 252 are dead but not yet removable, oldest xmin: 1887899920\n" +
				"	index scan needed: 808328 pages from table (6.25% of total) had 2317145 dead item identifiers removed\n" +
				"	index \"mytable_index1\": pages: 235675 in total, 5967 newly deleted, 174124 currently deleted, 168157 reusable\n" +
				"	index \"mytable_index2\": pages: 179 in total, 0 newly deleted, 0 currently deleted, 0 reusable\n" +
				"	I/O timings: read: 377482.257 ms, write: 8483.639 ms\n" +
				"	avg read rate: 104.788 MB/s, avg write rate: 19.082 MB/s\n" +
				"	buffer usage: 2692149 hits, 11619539 misses, 2115983 dirtied\n" +
				"	WAL usage: 4628822 records, 1983515 full page images, 4131405282 bytes\n" +
				"	system usage: CPU: user: 189.32 s, system: 84.28 s, elapsed: 866.30 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               true,
				"anti_wraparound":          true,
				"num_index_scans":          1,
				"pages_removed":            8141555,
				"rel_pages":                4783594,
				"pinskipped_pages":         0,
				"frozenskipped_pages":      10478504,
				"tuples_deleted":           2153407,
				"new_rel_tuples":           44326634,
				"new_dead_tuples":          252,
				"oldest_xmin":              1887899920,
				"lpdead_index_scan":        "needed",
				"lpdead_item_pages":        808328,
				"lpdead_item_page_percent": 6.25,
				"lpdead_items":             2317145,
				"blk_read_time":            377482.257,
				"blk_write_time":           8483.639,
				"read_rate_mb":             104.788,
				"write_rate_mb":            19.082,
				"vacuum_page_hit":          2692149,
				"vacuum_page_miss":         11619539,
				"vacuum_page_dirty":        2115983,
				"wal_records":              4628822,
				"wal_fpi":                  1983515,
				"wal_bytes":                4131405282,
				"rusage_user":              189.32,
				"rusage_kernel":            84.28,
				"elapsed_secs":             866.3,
				"index_vacuums": map[string]interface{}{
					"mytable_index1": map[string]interface{}{
						"num_pages":           235675,
						"pages_deleted":       174124,
						"pages_free":          168157,
						"pages_newly_deleted": 5967,
					},
					"mytable_index2": map[string]interface{}{
						"num_pages":           179,
						"pages_deleted":       0,
						"pages_free":          0,
						"pages_newly_deleted": 0,
					},
				},
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic vacuum of table \"alloydbadmin.public.heartbeat\": index scans: 0, elapsed time: 0 s, index vacuum time: 0 ms," +
				" pages: 0 removed, 1 remain, 0 skipped due to pins, 0 skipped frozen 0 skipped using mintxid," +
				" tuples: 60 removed, 1 remain, 0 are dead but not yet removable, oldest xmin: 1782," +
				" index scan not needed: 0 pages from table (0.00% of total) had 0 dead item identifiers removed," +
				" I/O timings: read: 0.000 ms, write: 0.000 ms," +
				" avg read rate: 0.000 MB/s, avg write rate: 0.000 MB/s," +
				" buffer usage: 42 hits, 0 misses, 0 dirtied," +
				" WAL usage: 3 records, 0 full page images, 286 bytes," +
				" system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.01 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "alloydbadmin",
			SchemaName:     "public",
			RelationName:   "heartbeat",
			Details: map[string]interface{}{
				"aggressive":               false,
				"anti_wraparound":          false,
				"num_index_scans":          0,
				"pages_removed":            0,
				"rel_pages":                1,
				"pinskipped_pages":         0,
				"frozenskipped_pages":      0,
				"tuples_deleted":           60,
				"new_rel_tuples":           1,
				"new_dead_tuples":          0,
				"oldest_xmin":              1782,
				"lpdead_index_scan":        "not needed",
				"lpdead_item_pages":        0,
				"lpdead_item_page_percent": 0,
				"lpdead_items":             0,
				"blk_read_time":            0,
				"blk_write_time":           0,
				"read_rate_mb":             0,
				"write_rate_mb":            0,
				"vacuum_page_hit":          42,
				"vacuum_page_miss":         0,
				"vacuum_page_dirty":        0,
				"wal_records":              3,
				"wal_fpi":                  0,
				"wal_bytes":                286,
				"rusage_user":              0.00,
				"rusage_kernel":            0.00,
				"elapsed_secs":             0.01,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: `automatic vacuum of table "maciek.public.t": index scans: 0
	pages: 0 removed, 74236 remain, 0 skipped due to pins, 0 skipped frozen
	tuples: 2502724 removed, 0 remain, 0 are dead but not yet removable, oldest xmin: 228570
	buffer usage: 75143 hits, 73378 misses, 73364 dirtied
	avg read rate: 2.480 MB/s, avg write rate: 2.479 MB/s
	system usage: CPU: user: 1.43 s, system: 1.54 s, elapsed: 231.20 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "maciek",
			SchemaName:     "public",
			RelationName:   "t",
			Details: map[string]interface{}{
				"aggressive":          false,
				"num_index_scans":     0,
				"pages_removed":       0,
				"rel_pages":           74236,
				"pinskipped_pages":    0,
				"frozenskipped_pages": 0,
				"new_rel_tuples":      0,
				"new_dead_tuples":     0,
				"tuples_deleted":      2502724,
				"oldest_xmin":         228570,
				"read_rate_mb":        2.480,
				"write_rate_mb":       2.479,
				"vacuum_page_hit":     75143,
				"vacuum_page_miss":    73378,
				"vacuum_page_dirty":   73364,
				"rusage_user":         1.43,
				"rusage_kernel":       1.54,
				"elapsed_secs":        231.20,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: `automatic vacuum of table "maciek.public.t": index scans: 0
        pages: 0 removed, 74240 remain, 74240 scanned (100.00% of total), 0 eagerly scanned
        tuples: 0 removed, 16777216 remain, 0 are dead but not yet removable
        removable cutoff: 5805, which was 1 XIDs old when operation ended
        frozen: 16771 pages from table (22.59% of total) had 3790126 tuples frozen
        visibility map: 16771 pages set all-visible, 16771 pages set all-frozen (0 were all-visible)
        index scan not needed: 0 pages from table (0.00% of total) had 0 dead item identifiers removed
        avg read rate: 53.257 MB/s, avg write rate: 13.520 MB/s
        buffer usage: 74279 hits, 74238 reads, 18846 dirtied
        WAL usage: 52414 records, 18877 full page images, 164664500 bytes, 470 buffers full
        system usage: CPU: user: 1.78 s, system: 1.14 s, elapsed: 10.89 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "maciek",
			SchemaName:     "public",
			RelationName:   "t",
			Details: map[string]interface{}{
				"aggressive":                false,
				"anti_wraparound":           false,
				"num_index_scans":           0,
				"pages_removed":             0,
				"rel_pages":                 74240,
				"frozen_page_percent":       22.59,
				"frozen_pages":              16771,
				"tuples_deleted":            0,
				"tuples_frozen":             3790126,
				"new_rel_tuples":            16777216,
				"new_dead_tuples":           0,
				"oldest_xmin":               5805,
				"oldest_xmin_age":           1,
				"lpdead_index_scan":         "not needed",
				"lpdead_item_pages":         0,
				"lpdead_item_page_percent":  0,
				"lpdead_items":              0,
				"scanned_pages":             74240,
				"scanned_pages_percent":     100,
				"eagerly_scanned_pages":     0,
				"read_rate_mb":              53.257,
				"write_rate_mb":             13.520,
				"vacuum_page_hit":           74279,
				"vacuum_page_miss":          74238,
				"vacuum_page_dirty":         18846,
				"vm_all_frozen_pages":       16771,
				"vm_all_visible_pages":      16771,
				"vm_prev_all_visible_pages": 0,
				"wal_records":               52414,
				"wal_fpi":                   18877,
				"wal_bytes":                 164664500,
				"wal_buffers_full":          470,
				"rusage_user":               1.78,
				"rusage_kernel":             1.14,
				"elapsed_secs":              10.89,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: `automatic vacuum of table "alloydbadmin.public.health_data_write": index scans: 1, elapsed time: 0 s, index vacuum time: 0 ms, pages: 0 removed, 1 remain, 1 scanned (100.00% of total) 0 skipped due to pins, 0 skipped frozen 0 skipped using mintxid 0 skipped pages due to vm all-visible, 1 nonempty pages, tuples: 60 removed, 1 remain, 0 are dead but not yet removable, removable cutoff: 61765272, which was 0 XIDs old when operation ended, new relfrozenxid: 61765271, which is 166 XIDs ahead of previous value, frozen: 0 pages from table (0.00% of total) had 0 tuples frozen
index scan needed: 1 pages from table (100.00% of total) had 60 dead item identifiers removed, max_dead_tuples:291, index "health_data_write_index": pages: 2 in total, 0 newly deleted, 0 currently deleted, 0 reusable, I/O timings: read: 0.000 ms, write: 0.000 ms, avg read rate: 0.000 MB/s, avg write rate: 0.000 MB/s, buffer usage: 50 hits, 0 misses, 0 dirtied, WAL usage: 7 records, 0 full page images, 864 bytes, system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.00 s prefetch hit: 1 prefetch io: 0 second prefetch hit: 1 second prefetch io: 0`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "alloydbadmin",
			SchemaName:     "public",
			RelationName:   "health_data_write",
			Details: map[string]interface{}{
				"aggressive":            false,
				"anti_wraparound":       false,
				"num_index_scans":       1,
				"pages_removed":         0,
				"rel_pages":             1,
				"scanned_pages":         1,
				"scanned_pages_percent": 100,

				"frozen_page_percent": 0,
				"frozen_pages":        0,
				"index_vacuums": map[string]interface{}{
					"health_data_write_index": map[string]int{
						"num_pages":           2,
						"pages_deleted":       0,
						"pages_free":          0,
						"pages_newly_deleted": 0,
					},
				},
				"tuples_deleted":           60,
				"tuples_frozen":            0,
				"new_rel_tuples":           1,
				"new_dead_tuples":          0,
				"new_relfrozenxid":         61765271,
				"new_relfrozenxid_diff":    166,
				"oldest_xmin":              61765272,
				"oldest_xmin_age":          0,
				"lpdead_index_scan":        "needed",
				"lpdead_item_page_percent": 100,
				"lpdead_item_pages":        1,
				"lpdead_items":             60,
				"blk_read_time":            0,
				"blk_write_time":           0,
				"read_rate_mb":             0,
				"write_rate_mb":            0,
				"vacuum_page_hit":          50,
				"vacuum_page_miss":         0,
				"vacuum_page_dirty":        0,
				"wal_records":              7,
				"wal_fpi":                  0,
				"wal_bytes":                864,
				"rusage_user":              0.00,
				"rusage_kernel":            0.00,
				"elapsed_secs":             0.00,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic aggressive vacuum of table \"demo_pgbench.public.pgbench_tellers\": index scans: 0" +
				" pages: 0 removed, 839 remain, 0 skipped due to pins, 705 skipped frozen" +
				"	tuples: 1849 removed, 2556 remain, 5 are dead but not yet removable, oldest xmin: 448424944" +
				"	buffer usage: 569 hits, 1 misses, 0 dirtied" +
				"	avg read rate: 0.064 MB/s, avg write rate: 0.000 MB/s" +
				"	system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.12 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "demo_pgbench",
			SchemaName:     "public",
			RelationName:   "pgbench_tellers",
			Details: map[string]interface{}{
				"aggressive":          true,
				"num_index_scans":     0,
				"pages_removed":       0,
				"rel_pages":           839,
				"pinskipped_pages":    0,
				"frozenskipped_pages": 705,
				"tuples_deleted":      1849,
				"new_rel_tuples":      2556,
				"new_dead_tuples":     5,
				"oldest_xmin":         448424944,
				"vacuum_page_hit":     569,
				"vacuum_page_miss":    1,
				"vacuum_page_dirty":   0,
				"read_rate_mb":        0.064,
				"write_rate_mb":       0.000,
				"rusage_kernel":       0.00,
				"rusage_user":         0.00,
				"elapsed_secs":        0.12,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: `automatic aggressive vacuum to prevent wraparound of table "mydb.myschema.mytable": index scans: 1
	pages: 0 removed, 300815 remain, 40572 scanned (13.49% of total)
	tuples: 2867 removed, 16861077 remain, 0 are dead but not yet removable
	tuples missed: 5 dead from 1 pages not removed due to cleanup lock contention
	removable cutoff: 3555970282, which was 0 XIDs old when operation ended
	new relfrozenxid: 3506326394, which is 195284419 XIDs ahead of previous value
	new relminmxid: 83, which is 5 MXIDs ahead of previous value
	index scan needed: 11169 pages from table (3.71% of total) had 160440 dead item identifiers removed
	index "index1": pages: 46608 in total, 0 newly deleted, 0 currently deleted, 0 reusable
	index "index2": pages: 9365 in total, 2 newly deleted, 2 currently deleted, 0 reusable
	index "index3": pages: 38252 in total, 129 newly deleted, 14414 currently deleted, 14285 reusable
	index "index4": pages: 59530 in total, 0 newly deleted, 21608 currently deleted, 21608 reusable
	I/O timings: read: 1661.751 ms, write: 283.343 ms
	avg read rate: 76.468 MB/s, avg write rate: 28.413 MB/s
	buffer usage: 79150 hits, 206012 misses, 76546 dirtied
	WAL usage: 93766 records, 71348 full page images, 169121919 bytes
	system usage: CPU: user: 4.49 s, system: 1.30 s, elapsed: 21.04 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               true,
				"anti_wraparound":          true,
				"num_index_scans":          1,
				"pages_removed":            0,
				"rel_pages":                300815,
				"scanned_pages":            40572,
				"scanned_pages_percent":    13.49,
				"tuples_deleted":           2867,
				"new_rel_tuples":           16861077,
				"new_dead_tuples":          0,
				"missed_dead_tuples":       5,
				"missed_dead_pages":        1,
				"oldest_xmin":              3555970282,
				"oldest_xmin_age":          0,
				"new_relfrozenxid":         3506326394,
				"new_relfrozenxid_diff":    195284419,
				"new_relminmxid":           83,
				"new_relminmxid_diff":      5,
				"lpdead_index_scan":        "needed",
				"lpdead_item_pages":        11169,
				"lpdead_item_page_percent": 3.71,
				"lpdead_items":             160440,
				"blk_read_time":            1661.751,
				"blk_write_time":           283.343,
				"read_rate_mb":             76.468,
				"write_rate_mb":            28.413,
				"vacuum_page_hit":          79150,
				"vacuum_page_miss":         206012,
				"vacuum_page_dirty":        76546,
				"wal_records":              93766,
				"wal_fpi":                  71348,
				"wal_bytes":                169121919,
				"rusage_user":              4.49,
				"rusage_kernel":            1.30,
				"elapsed_secs":             21.04,
				"index_vacuums": map[string]interface{}{
					"index1": map[string]interface{}{
						"num_pages":           46608,
						"pages_newly_deleted": 0,
						"pages_deleted":       0,
						"pages_free":          0,
					},
					"index2": map[string]interface{}{
						"num_pages":           9365,
						"pages_newly_deleted": 2,
						"pages_deleted":       2,
						"pages_free":          0,
					},
					"index3": map[string]interface{}{
						"num_pages":           38252,
						"pages_newly_deleted": 129,
						"pages_deleted":       14414,
						"pages_free":          14285,
					},
					"index4": map[string]interface{}{
						"num_pages":           59530,
						"pages_newly_deleted": 0,
						"pages_deleted":       21608,
						"pages_free":          21608,
					},
				},
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: `automatic vacuum of table "postgres.public.test": index scans: 0
	pages: 0 removed, 442496 remain, 442496 scanned (100.00% of total)
	tuples: 0 removed, 100000000 remain, 0 are dead but not yet removable
	removable cutoff: 768, which was 0 XIDs old when operation ended
	frozen: 0 pages from table (0.00% of total) had 0 tuples frozen
	index scan not needed: 0 pages from table (0.00% of total) had 0 dead item identifiers removed
	avg read rate: 24.523 MB/s, avg write rate: 24.641 MB/s
	buffer usage: 444687 hits, 440385 misses, 442496 dirtied
	WAL usage: 442479 records, 14 full page images, 26221148 bytes
	system usage: CPU: user: 14.23 s, system: 10.10 s, elapsed: 140.29 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "postgres",
			SchemaName:     "public",
			RelationName:   "test",
			Details: map[string]interface{}{
				"aggressive":               false,
				"anti_wraparound":          false,
				"num_index_scans":          0,
				"pages_removed":            0,
				"rel_pages":                442496,
				"scanned_pages":            442496,
				"scanned_pages_percent":    100,
				"tuples_deleted":           0,
				"new_rel_tuples":           100000000,
				"new_dead_tuples":          0,
				"oldest_xmin":              768,
				"oldest_xmin_age":          0,
				"frozen_pages":             0,
				"frozen_page_percent":      0,
				"tuples_frozen":            0,
				"vacuum_page_hit":          444687,
				"vacuum_page_miss":         440385,
				"vacuum_page_dirty":        442496,
				"read_rate_mb":             24.523,
				"write_rate_mb":            24.641,
				"rusage_kernel":            10.1,
				"rusage_user":              14.23,
				"elapsed_secs":             140.29,
				"wal_bytes":                26221148,
				"wal_fpi":                  14,
				"wal_records":              442479,
				"lpdead_index_scan":        "not needed",
				"lpdead_item_pages":        0,
				"lpdead_item_page_percent": 0,
				"lpdead_items":             0,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "automatic analyze of table \"postgres.public.pgbench_branches\" system usage: CPU 1.02s/2.08u sec elapsed 108.25 sec",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOANALYZE_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "postgres",
			SchemaName:     "public",
			RelationName:   "pgbench_branches",
			Details: map[string]interface{}{
				"rusage_kernel": 1.02,
				"rusage_user":   2.08,
				"elapsed_secs":  108.25,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "automatic analyze of table \"demo_pgbench.public.pgbench_history\" system usage: CPU: user: 0.23 s, system: 0.01 s, elapsed: 0.89 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOANALYZE_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "demo_pgbench",
			SchemaName:     "public",
			RelationName:   "pgbench_history",
			Details: map[string]interface{}{
				"rusage_kernel": 0.01,
				"rusage_user":   0.23,
				"elapsed_secs":  0.89,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "automatic analyze of table \"mydb.myschema.mytable\"\n" +
				"	I/O timings: read: 1.027 ms, write: 0.000 ms\n" +
				"	avg read rate: 1.339 MB/s, avg write rate: 8.705 MB/s\n" +
				"	buffer usage: 1369 hits, 6 misses, 39 dirtied\n" +
				"	system usage: CPU: user: 0.02 s, system: 0.00 s, elapsed: 0.03 s",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOANALYZE_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"blk_read_time":      1.027,
				"blk_write_time":     0.000,
				"read_rate_mb":       1.339,
				"write_rate_mb":      8.705,
				"analyze_page_hit":   1369,
				"analyze_page_miss":  6,
				"analyze_page_dirty": 39,
				"rusage_user":        0.02,
				"rusage_kernel":      0.00,
				"elapsed_secs":       0.03,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: `automatic analyze of table "mydb.myschema.mytable"
	delay time: 24.769 ms
	I/O timings: read: 9066.817 ms, write: 0.000 ms
	avg read rate: 26.022 MB/s, avg write rate: 0.000 MB/s
	buffer usage: 60364 hits, 33998 reads, 0 dirtied
	WAL usage: 0 records, 0 full page images, 0 bytes, 0 buffers full
	system usage: CPU: user: 1.14 s, system: 0.41 s, elapsed: 10.20 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOANALYZE_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"blk_read_time":      9066.817,
				"blk_write_time":     0.000,
				"read_rate_mb":       26.022,
				"write_rate_mb":      0.000,
				"analyze_page_hit":   60364,
				"analyze_page_miss":  33998,
				"analyze_page_dirty": 0,
				"rusage_user":        1.14,
				"rusage_kernel":      0.41,
				"elapsed_secs":       10.20,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: `automatic vacuum of table "mydb.myschema.mytable": index scans: 0
	pages: 0 removed, 100 remain, 100 scanned (100.00% of total), 0 eagerly scanned
	tuples: 0 removed, 1000 remain, 0 are dead but not yet removable
	delay time: 4406.851 ms
	I/O timings: read: 1.250 ms, write: 0.310 ms
	avg read rate: 1.000 MB/s, avg write rate: 0.000 MB/s
	buffer usage: 200 hits, 100 reads, 0 dirtied
	WAL usage: 0 records, 0 full page images, 0 bytes, 0 buffers full
	system usage: CPU: user: 0.10 s, system: 0.05 s, elapsed: 1.00 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":            false,
				"anti_wraparound":       false,
				"num_index_scans":       0,
				"pages_removed":         0,
				"rel_pages":             100,
				"scanned_pages":         100,
				"scanned_pages_percent": 100,
				"eagerly_scanned_pages": 0,
				"tuples_deleted":        0,
				"new_rel_tuples":        1000,
				"new_dead_tuples":       0,
				"blk_read_time":         1.250,
				"blk_write_time":        0.310,
				"read_rate_mb":          1.000,
				"write_rate_mb":         0.000,
				"vacuum_page_hit":       200,
				"vacuum_page_miss":      100,
				"vacuum_page_dirty":     0,
				"wal_records":           0,
				"wal_fpi":               0,
				"wal_bytes":             0,
				"wal_buffers_full":      0,
				"rusage_user":           0.10,
				"rusage_kernel":         0.05,
				"elapsed_secs":          1.00,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: `automatic analyze of table "mydb.myschema.mytable"
	delay time: 24.769 ms
	I/O timings: read: 9066.817 ms, write: 0.000 ms
	avg read rate: 26.022 MB/s, avg write rate: 0.000 MB/s
	buffer usage: 60364 hits, 33998 reads, 0 dirtied
	WAL usage: 0 records, 0 full page images, 0 bytes, 0 full page image bytes, 0 buffers full
	system usage: CPU: user: 1.14 s, system: 0.41 s, elapsed: 10.20 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOANALYZE_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"blk_read_time":      9066.817,
				"blk_write_time":     0.000,
				"read_rate_mb":       26.022,
				"write_rate_mb":      0.000,
				"analyze_page_hit":   60364,
				"analyze_page_miss":  33998,
				"analyze_page_dirty": 0,
				"rusage_user":        1.14,
				"rusage_kernel":      0.41,
				"elapsed_secs":       10.20,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: `automatic vacuum of table "mydb.myschema.mytable": index scans: 1
	pages: 0 removed, 100 remain, 100 scanned (100.00% of total), 0 eagerly scanned
	tuples: 0 removed, 1000 remain, 0 are dead but not yet removable
	index scan needed: 5 pages from table (5.00% of total) had 20 dead item identifiers removed
	parallel workers: index vacuum: 2 planned, 2 launched in total
	parallel workers: index cleanup: 2 planned, 1 launched
	index "mytable_pkey": pages: 10 in total, 0 newly deleted, 0 currently deleted, 0 reusable
	avg read rate: 1.000 MB/s, avg write rate: 0.000 MB/s
	buffer usage: 200 hits, 100 reads, 0 dirtied
	WAL usage: 0 records, 0 full page images, 0 bytes, 0 full page image bytes, 0 buffers full
	memory usage: dead item storage 0.01 MB accumulated across 1 reset (limit 64.00 MB each)
	system usage: CPU: user: 0.10 s, system: 0.05 s, elapsed: 1.00 s`,
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_AUTOVACUUM_COMPLETED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Database:       "mydb",
			SchemaName:     "myschema",
			RelationName:   "mytable",
			Details: map[string]interface{}{
				"aggressive":               false,
				"anti_wraparound":          false,
				"num_index_scans":          1,
				"pages_removed":            0,
				"rel_pages":                100,
				"scanned_pages":            100,
				"scanned_pages_percent":    100,
				"eagerly_scanned_pages":    0,
				"tuples_deleted":           0,
				"new_rel_tuples":           1000,
				"new_dead_tuples":          0,
				"lpdead_index_scan":        "needed",
				"lpdead_item_pages":        5,
				"lpdead_item_page_percent": 5,
				"lpdead_items":             20,
				"index_vacuums": map[string]map[string]int64{
					"mytable_pkey": {"num_pages": 10, "pages_newly_deleted": 0, "pages_deleted": 0, "pages_free": 0},
				},
				"read_rate_mb":      1.000,
				"write_rate_mb":     0.000,
				"vacuum_page_hit":   200,
				"vacuum_page_miss":  100,
				"vacuum_page_dirty": 0,
				"wal_records":       0,
				"wal_fpi":           0,
				"wal_bytes":         0,
				"wal_buffers_full":  0,
				"rusage_user":       0.10,
				"rusage_kernel":     0.05,
				"elapsed_secs":      1.00,
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "skipping vacuum of \"mytable\" --- lock not available",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_SKIPPING_VACUUM_LOCK_NOT_AVAILABLE,
			UUID:           uuid.UUID{1},
			Details: map[string]interface{}{
				"relation_name": "mytable",
			},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "skipping analyze of \"pgbench_tellers\" --- lock not available",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_SKIPPING_ANALYZE_LOCK_NOT_AVAILABLE,
			UUID:           uuid.UUID{1},
			Details: map[string]interface{}{
				"relation_name": "pgbench_tellers",
			},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Statement cancellation (other than lock timeout)
	{
		[]state.LogLine{{
			Content:  "canceling statement due to user request",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_CANCELED_USER,
			Query:              "SELECT 1",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 8,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "canceling statement due to statement timeout",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_CANCELED_TIMEOUT,
			Query:              "SELECT 1",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 8,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	// Server events
	{
		[]state.LogLine{{
			Content:  "server process (PID 660) was terminated by signal 6: Aborted",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failed process was running: SELECT pg_advisory_lock(1, 2);",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "terminating any other active server processes",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "terminating connection because of crash of another server process",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
			UUID:     uuid.UUID{2},
		}, {
			Content:  "The postmaster has commanded this server process to roll back the current transaction and exit, because another server process exited abnormally and possibly corrupted shared memory.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "In a moment you should be able to reconnect to the database and repeat your command.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "all server processes terminated; reinitializing",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_SERVER_CRASHED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			UUID:           uuid.UUID{1},
			RelatedPids:    []int32{660},
			Details: map[string]interface{}{
				"process_type": "server process",
				"process_pid":  660,
				"signal":       6,
			},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 28,
				ByteEnd:   58,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_CRASHED,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_CRASHED,
			LogLevel:           pganalyze_collector.LogLineInformation_WARNING,
			UUID:               uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_CRASHED,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "redirecting log output to logging collector process",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "ending log output to stderr",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "database system was shut down at 2017-05-03 23:23:37 UTC",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "MultiXact member wraparound protections are now enabled",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "database system is ready to accept connections",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "database system was shut down in recovery at 2017-05-05 20:17:07 UTC",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "entering standby mode",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "database system is ready to accept read only connections",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "database system was interrupted; last known up at 2017-05-07 22:33:02 UTC",
		}, {
			Content: "database system was not properly shut down; automatic recovery in progress",
		}, {
			Content:  "database system shutdown was interrupted; last known up at 2017-05-05 20:17:07 UTC",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}, {
			Content:  "database system was interrupted while in recovery at 2017-05-05 20:17:07 UTC",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "This probably means that some data is corrupted and you will have to use the last backup for recovery.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "database system was interrupted while in recovery at log time 2017-05-05 20:17:07 UTC",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{2},
		}, {
			Content:  "If this has occurred more than once some data might be corrupted and you might need to choose an earlier recovery target.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START_RECOVERING,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START_RECOVERING,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START_RECOVERING,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START_RECOVERING,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_START_RECOVERING,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			UUID:               uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: "received smart shutdown request",
		}, {
			Content: "received fast shutdown request",
		}, {
			Content: "aborting any active transactions",
		}, {
			Content: "shutting down",
		}, {
			Content: "the database system is shutting down",
		}, {
			Content: "database system is shut down",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_SHUTDOWN,
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "temporary file: path \"base/pgsql_tmp/pgsql_tmp15967.0\", size 200204288",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "alter table pgbench_accounts add primary key (aid)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_SERVER_TEMP_FILE_CREATED,
			UUID:           uuid.UUID{1},
			Query:          "alter table pgbench_accounts add primary key (aid)",
			Details: map[string]interface{}{
				"file": "base/pgsql_tmp/pgsql_tmp15967.0",
				"size": 200204288,
			},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 50,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content: "could not open usermap file \"/var/lib/pgsql/9.5/data/pg_ident.conf\": No such file or directory",
		}, {
			Content: "could not link file \"pg_xlog/xlogtemp.26115\" to \"pg_xlog/000000010000021B000000C5\": File exists",
		}, {
			Content: "unexpected pageaddr 2D5/12000000 in log segment 00000001000002D500000022, offset 0",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_MISC,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 29,
				ByteEnd:   66,
				Kind:      state.OpsLogSecret,
			}, {
				ByteStart: 69,
				ByteEnd:   94,
				Kind:      state.OpsLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_MISC,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 21,
				ByteEnd:   43,
				Kind:      state.OpsLogSecret,
			}, {
				ByteStart: 49,
				ByteEnd:   81,
				Kind:      state.OpsLogSecret,
			}, {
				ByteStart: 84,
				ByteEnd:   95,
				Kind:      state.OpsLogSecret,
			}},
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_MISC,
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "out of memory",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failed on request of size 324589128.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT 123",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SERVER_OUT_OF_MEMORY,
			UUID:               uuid.UUID{1},
			Query:              "SELECT 123",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 10,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "server process (PID 123) was terminated by signal 9: Killed",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Classification: pganalyze_collector.LogLineInformation_SERVER_OUT_OF_MEMORY,
			Details: map[string]interface{}{
				"process_type": "server process",
				"process_pid":  123,
				"signal":       9,
			},
			RelatedPids:        []int32{123},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "page verification failed, calculated checksum 20919 but expected 15254",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
		}, {
			Content:  "invalid page in block 335458 of relation base/16385/99454",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_WARNING,
			Classification:     pganalyze_collector.LogLineInformation_SERVER_INVALID_CHECKSUM,
			ReviewedForSecrets: true,
		}, {
			LogLevel:       pganalyze_collector.LogLineInformation_ERROR,
			Classification: pganalyze_collector.LogLineInformation_SERVER_INVALID_CHECKSUM,
			UUID:           uuid.UUID{1},
			Query:          "SELECT 1",
			Details: map[string]interface{}{
				"block": 335458,
				"file":  "base/16385/99454",
			},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 8,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "received SIGHUP, reloading configuration files",
		}, {
			Content: "parameter \"log_autovacuum_min_duration\" changed to \"0\"",
		}, {
			Content: "parameter \"shared_preload_libraries\" cannot be changed without restarting the server",
		}, {
			Content: "configuration file \"/var/lib/postgresql/data/postgresql.auto.conf\" contains errors; unaffected changes were applied",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_RELOAD,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_RELOAD,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_RELOAD,
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_SERVER_RELOAD,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "worker process: parallel worker for PID 30491 (PID 31458) exited with exit code 1",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failed process was running: SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_SERVER_PROCESS_EXITED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			UUID:           uuid.UUID{1},
			Details: map[string]interface{}{
				"process_type": "parallel worker",
				"process_pid":  31458,
				"parent_pid":   30491,
				"exit_code":    1,
			},
			RelatedPids:        []int32{31458, 30491},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 28,
				ByteEnd:   36,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "worker process: logical replication launcher (PID 17443) exited with exit code 1",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_SERVER_PROCESS_EXITED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Details: map[string]interface{}{
				"process_type": "logical replication launcher",
				"process_pid":  17443,
				"exit_code":    1,
			},
			RelatedPids:        []int32{17443},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "worker process: logical replication launcher (PID 17443) was terminated by signal 9",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification: pganalyze_collector.LogLineInformation_SERVER_PROCESS_EXITED,
			LogLevel:       pganalyze_collector.LogLineInformation_LOG,
			Details: map[string]interface{}{
				"process_type": "logical replication launcher",
				"process_pid":  17443,
				"signal":       9,
			},
			RelatedPids:        []int32{17443},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "using stale statistics instead of current ones because stats collector is not responding",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_STATS_COLLECTOR_TIMEOUT,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "pgstat wait timeout",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_SERVER_STATS_COLLECTOR_TIMEOUT,
			LogLevel:           pganalyze_collector.LogLineInformation_WARNING,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Standby
	{
		[]state.LogLine{{
			Content:  "restored log file \"00000006000004E80000009C\" from archive",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_RESTORED_WAL_FROM_ARCHIVE,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "started streaming WAL from primary at 4E8/9E000000 on timeline 6",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STARTED_STREAMING,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "restarted WAL streaming at 3E/62000000 on timeline 3",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STARTED_STREAMING,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "could not receive data from WAL stream: SSL error: sslv3 alert unexpected message",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STREAMING_INTERRUPTED,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 40,
				ByteEnd:   81,
				Kind:      state.OpsLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "terminating walreceiver process due to administrator command",
			LogLevel: pganalyze_collector.LogLineInformation_FATAL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STOPPED_STREAMING,
			LogLevel:           pganalyze_collector.LogLineInformation_FATAL,
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "canceling statement due to conflict with recovery",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "User was holding a relation lock for too long.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "canceling statement due to conflict with recovery",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{2},
		}, {
			Content:  "User was holding shared buffer pin for too long.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STATEMENT_CANCELED,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STATEMENT_CANCELED,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			UUID:               uuid.UUID{2},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{2},
			ReviewedForSecrets: true,
		}},
		nil,
	}, { // 19+ separates the startup deadlock from the buffer pin deadlock
		[]state.LogLine{{
			Content:  "canceling statement due to conflict with recovery",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "User transaction caused deadlock with recovery.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STATEMENT_CANCELED,
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "consistent recovery state reached at 4E8/9E0979A8",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_CONSISTENT_RECOVERY_STATE,
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			ReviewedForSecrets: true,
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "canceling statement due to conflict with recovery",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "User query might have needed to see row versions that must be removed.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_STATEMENT_CANCELED,
			Query:              "SELECT 1",
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 8,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "according to history file, WAL location 2D5/22000000 belongs to timeline 3, but previous recovered WAL file came from timeline 4",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_STANDBY_INVALID_TIMELINE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Constraint violations
	{
		[]state.LogLine{{
			Content:  "duplicate key value violates unique constraint \"test_constraint\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Key (b, c)=(12345, mysecretdata) already exists.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "INSERT INTO a (b, c) VALUES ($1,$2) RETURNING id",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_UNIQUE_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO a (b, c) VALUES ($1,$2) RETURNING id",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 12,
				ByteEnd:   31,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 0,
				ByteEnd:   48,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "duplicate key value violates unique constraint \"query_stats_pkey\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "COPY query_stats(\"database_id\",\"fingerprint\",\"collected_at\",\"collected_interval_secs\") FROM STDIN BINARY",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}, {
			Content:  "COPY query_stats, line 1",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "Key (database_id, fingerprint, postgres_role_id, collected_at)=(123, \\x025352e69ba951615a192c04aa3b217cad54b390f9, 2019-01-13 19:36:00) already exists.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_UNIQUE_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "COPY query_stats(\"database_id\",\"fingerprint\",\"collected_at\",\"collected_interval_secs\") FROM STDIN BINARY",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 0,
				ByteEnd:   104,
				Kind:      state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 64,
				ByteEnd:   134,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	}, {
		[]state.LogLine{{
			Content:  "insert or update on table \"weather\" violates foreign key constraint \"weather_city_fkey\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Key (city)=(Berkeley) is not present in table \"cities\".",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "INSERT INTO weather VALUES ('Berkeley', 45, 53, 0.0, '1994-11-28');",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_FOREIGN_KEY_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO weather VALUES ('Berkeley', 45, 53, 0.0, '1994-11-28');",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 12,
				ByteEnd:   20,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 0,
				ByteEnd:   67,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "update or delete on table \"test\" violates foreign key constraint \"test_fkey\" on table \"othertest\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Key (id)=(123) is still referenced from table \"othertest\".",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "DELETE FROM test WHERE id = 123",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_FOREIGN_KEY_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "DELETE FROM test WHERE id = 123",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 10,
				ByteEnd:   13,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 0,
				ByteEnd:   31,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "null value in column \"mycolumn\" violates not-null constraint",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failing row contains (null, secret).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "INSERT INTO \"test\" (\"mycolumn\", \"mysecret\") VALUES ($1) RETURNING \"id\"",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_NOT_NULL_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO \"test\" (\"mycolumn\", \"mysecret\") VALUES ($1) RETURNING \"id\"",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 22,
				ByteEnd:   34,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 0,
				ByteEnd:   70,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "new row for relation \"test\" violates check constraint \"positive_value_check\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failing row contains (-123).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "check constraint \"valid_tag\" is violated by some row",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "column \"mycolumn\" of table \"test\" contains values that violate the new constraint",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "value for domain mydomain violates check constraint \"mydomain_check\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 22,
				ByteEnd:   26,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "conflicting key value violates exclusion constraint \"reservation_during_excl\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Key (during)=([\"2010-01-01 14:45:00\",\"2010-01-01 15:45:00\")) conflicts with existing key (during)=([\"2010-01-01 11:30:00\",\"2010-01-01 15:00:00\")).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "INSERT INTO reservation VALUES ('[2010-01-01 14:45, 2010-01-01 15:45)');",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_EXCLUSION_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO reservation VALUES ('[2010-01-01 14:45, 2010-01-01 15:45)');",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 14,
				ByteEnd:   59,
				Kind:      state.TableDataLogSecret,
			}, {
				ByteStart: 99,
				ByteEnd:   144,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 72,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "syntax error at or near \"WHERE\" at character 26",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM abc LIMIT 2 WHERE id=1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SYNTAX_ERROR,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM abc LIMIT 2 WHERE id=1",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 25,
				ByteEnd:   30,
				Kind:      state.ParsingErrorLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{
				{
					ByteEnd: 36,
					Kind:    state.StatementTextLogSecret,
				},
				{
					ByteEnd: 36,
					Kind:    state.ParsingErrorLogSecret,
				},
			},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "syntax error at end of input",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM (SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SYNTAX_ERROR,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM (SELECT 1",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{
				{
					ByteEnd: 23,
					Kind:    state.StatementTextLogSecret,
				},
				{
					ByteEnd: 23,
					Kind:    state.ParsingErrorLogSecret,
				},
			},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "invalid input syntax for integer: \"A\" at character 40",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM table WHERE int_column = 'A'",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INVALID_INPUT_SYNTAX,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM table WHERE int_column = 'A'",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 35,
				ByteEnd:   36,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 42,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "invalid input syntax for type json",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Escape sequence \"\\1\" is invalid.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "JSON data, line 1: ...',n ''foobar: \\1...",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "SELECT $1::json",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INVALID_INPUT_SYNTAX,
			UUID:               uuid.UUID{1},
			Query:              "SELECT $1::json",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 17,
				ByteEnd:   19,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 19,
				ByteEnd:   41,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 15,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "value too long for type character varying(3)",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "INSERT INTO x(y) VALUES ('zzzzz')",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_TOO_LONG_FOR_TYPE,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO x(y) VALUES ('zzzzz')",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 33,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "invalid value \"string\" for \"YYYY\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Value must be an integer.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT to_timestamp($1, 'YYYY-mm-DD')",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INVALID_VALUE,
			UUID:               uuid.UUID{1},
			Query:              "SELECT to_timestamp($1, 'YYYY-mm-DD')",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 15,
				ByteEnd:   21,
				Kind:      state.TableDataLogSecret,
			}, {
				ByteStart: 28,
				ByteEnd:   32,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 37,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "malformed array literal: \"a, b\" at character 33",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Array value must start with \"{\" or dimension information.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT * FROM x WHERE id = ANY ('a, b')",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_MALFORMED_ARRAY_LITERAL,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM x WHERE id = ANY ('a, b')",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 26,
				ByteEnd:   30,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 39,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "malformed array literal: \"{\"{\\\"bad\\\":\\\"data\\\"}\"}\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Unexpected array element.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "SELECT $1::text[]",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_MALFORMED_ARRAY_LITERAL,
			UUID:               uuid.UUID{1},
			Query:              "SELECT $1::text[]",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 26,
				ByteEnd:   48,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 17,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "subquery in FROM must have an alias at character 15",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "For example, FROM (SELECT ...) [AS] foo.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "SELECT * FROM (SELECT 1)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SUBQUERY_MISSING_ALIAS,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM (SELECT 1)",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 24,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "INSERT has more expressions than target columns at character 341",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "INSERT INTO x(y) VALUES (1, 2)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INSERT_TARGET_COLUMN_MISMATCH,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO x(y) VALUES (1, 2)",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 30,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "op ANY/ALL (array) requires array on right side at character 33",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM x WHERE id = ANY ($1)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ANY_ALL_REQUIRES_ARRAY,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM x WHERE id = ANY ($1)",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 35,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column \"abc.def\" must appear in the GROUP BY clause or be used in an aggregate function at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT def, MAX(def) FROM abc",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_MISSING_FROM_GROUP_BY,
			UUID:               uuid.UUID{1},
			Query:              "SELECT def, MAX(def) FROM abc",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 29,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "relation \"x\" does not exist at character 15",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_RELATION_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 15,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column x.y does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT y FROM x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT y FROM x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 15,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column \"y\" does not exist at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT y FROM x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT y FROM x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 15,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column \"y\" of relation \"x\" does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "ALTER TABLE x DROP COLUMN y;",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "ALTER TABLE x DROP COLUMN y;",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 28,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column reference \"z\" is ambiguous at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT z FROM x, y",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_REFERENCE_AMBIGUOUS,
			UUID:               uuid.UUID{1},
			Query:              "SELECT z FROM x, y",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 18,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "operator does not exist: boolean || boolean at character 13",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "No operator matches the given name and argument type(s). You might need to add explicit type casts.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "SELECT true || true",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OPERATOR_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT true || true",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 19,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "function x(integer) does not exist at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "No function matches the given name and argument types. You might need to add explicit type casts.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "SELECT x(1);",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_FUNCTION_DOES_NOT_EXIST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT x(1);",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 12,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "permission denied for schema my_schema at character 25",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT * FROM my_schema.table",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			UUID:               uuid.UUID{1},
			Query:              "SELECT * FROM my_schema.table",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 29,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "current transaction is aborted, commands ignored until end of transaction block",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT 1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_TRANSACTION_IS_ABORTED,
			UUID:               uuid.UUID{1},
			Query:              "SELECT 1",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 8,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "there is no unique or exclusion constraint matching the ON CONFLICT specification",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "INSERT INTO x (y, z) VALUES ('a', 1) ON CONFLICT (y) DO UPDATE SET z = EXCLUDED.z",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ON_CONFLICT_NO_CONSTRAINT_MATCH,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO x (y, z) VALUES ('a', 1) ON CONFLICT (y) DO UPDATE SET z = EXCLUDED.z",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 81,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "ON CONFLICT DO UPDATE command cannot affect row a second time",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "INSERT INTO x (y, z) VALUES ('a', 1), ('a', 2) ON CONFLICT (y) DO UPDATE SET z = EXCLUDED.z",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}, {
			Content:  "Ensure that no rows proposed for insertion within the same command have duplicate constrained values.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ON_CONFLICT_ROW_AFFECTED_TWICE,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO x (y, z) VALUES ('a', 1), ('a', 2) ON CONFLICT (y) DO UPDATE SET z = EXCLUDED.z",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 91,
				Kind:    state.StatementTextLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "column \"abc\" cannot be cast to type \"date\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT abc::date FROM x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_CANNOT_BE_CAST,
			UUID:               uuid.UUID{1},
			Query:              "SELECT abc::date FROM x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 23,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "division by zero",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT 1/0",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_DIVISION_BY_ZERO,
			UUID:               uuid.UUID{1},
			Query:              "SELECT 1/0",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 10,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "cannot drop table x because other objects depend on it",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "view a depends on table x",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "Use DROP ... CASCADE to drop the dependent objects too.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "DROP TABLE x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CANNOT_DROP,
			UUID:               uuid.UUID{1},
			Query:              "DROP TABLE x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 12,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "integer out of range",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "INSERT INTO x(y) VALUES (10000000000000)",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INTEGER_OUT_OF_RANGE,
			UUID:               uuid.UUID{1},
			Query:              "INSERT INTO x(y) VALUES (10000000000000)",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 40,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	// bigint/smallint out of range are the same class as integer out of range
	{
		[]state.LogLine{{
			Content:  "bigint out of range",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INTEGER_OUT_OF_RANGE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "value \"32768\" is out of range for type smallint at character 25",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INTEGER_OUT_OF_RANGE,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 7,
				ByteEnd:   12,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	// Non-integer out-of-range/overflow errors are VALUE_OUT_OF_RANGE; the offending value is redacted
	{
		[]state.LogLine{{
			Content:  "interval field value out of range: \"2147483648 days\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_OUT_OF_RANGE,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 36,
				ByteEnd:   51,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "\"1e400\" is out of range for type double precision at character 12",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_OUT_OF_RANGE,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 1,
				ByteEnd:   6,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	// Fixed-form out-of-range messages carry no user value, so nothing is redacted. "block number
	// out of range" is included: the number exceeds the range of the (uint32) block number type.
	{
		[]state.LogLine{{
			Content:  "numeric field overflow",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "timestamp out of range",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "block number out of range: 4294967296",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_OUT_OF_RANGE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_OUT_OF_RANGE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_VALUE_OUT_OF_RANGE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// "does not exist" family: relkinds fold into RELATION_, procedure/aggregate + quoted names into
	// FUNCTION_, column variants into COLUMN_, and the long tail of object types into OBJECT_.
	{
		[]state.LogLine{{
			Content:  "table \"missing_tbl\" does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "procedure ptest9(integer) does not exist at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "function \"my_func\" does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "column \"c\" named in key does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "column number 4 of relation \"t\" does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "role \"regress_role\" does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "collation \"c\" for encoding \"UTF8\" does not exist at character 30",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "large object 999 does not exist",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_RELATION_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_FUNCTION_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_FUNCTION_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COLUMN_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Runtime/data partition errors share errcode 23514 with check constraint violations. The
	// "no partition ... found for row" form carries a data-bearing "Partition key ..." detail.
	{
		[]state.LogLine{{
			Content:  "no partition of relation \"measurement\" found for row",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Partition key of the failing row contains (a) = (5).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "partition constraint of relation \"part_2\" is violated by some row",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 42,
				ByteEnd:   51,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// WITH CHECK OPTION violation (44000) carries a data-bearing "Failing row contains" detail
	{
		[]state.LogLine{{
			Content:  "new row violates check option for view \"my_view\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failing row contains (1, 2).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WITH_CHECK_OPTION_VIOLATION,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 22,
				ByteEnd:   26,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	// Non-updatable view DML errors (55000 view-level, 0A000 column-level) share one classification
	{
		[]state.LogLine{{
			Content:  "cannot insert into view \"my_view\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "cannot update column \"c\" of view \"my_view\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "cannot delete from view \"my_view\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CANNOT_MODIFY_VIEW,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CANNOT_MODIFY_VIEW,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CANNOT_MODIFY_VIEW,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Duplicate-object DDL conflicts (OBJECT_ALREADY_EXISTS) and wrong-object-type errors
	// (WRONG_OBJECT_TYPE); the non-object "is not a valid ..." forms stay unclassified.
	{
		[]state.LogLine{{
			Content:  "relation \"foo\" already exists",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "column \"c\" of relation \"t\" already exists",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "function alt_func2(integer) already exists in schema \"s\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "\"foo\" is not an index",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "\"bar\" is a view",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "\"baz\" is not a partitioned table",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "\"qux\" is not a partition of partitioned table \"parent\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "ALTER action DETACH PARTITION cannot be performed on relation \"p\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_ALREADY_EXISTS,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_ALREADY_EXISTS,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OBJECT_ALREADY_EXISTS,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WRONG_OBJECT_TYPE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WRONG_OBJECT_TYPE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WRONG_OBJECT_TYPE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WRONG_OBJECT_TYPE,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_WRONG_OBJECT_TYPE,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// Partitioning DDL/operation errors are one broad classification; nothing is redacted
	{
		[]state.LogLine{{
			Content:  "partition \"p1\" would overlap partition \"p2\" at character 20",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "cannot attach index \"idx\" as a partition of index \"pidx\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "cannot use column reference in partition bound expression at character 5",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "remainder for hash partition must be less than modulus",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "invalid bound specification for a range partition at character 10",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARTITION_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARTITION_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARTITION_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARTITION_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARTITION_ERROR,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// SQL/JSON errors: fixed-text forms redact nothing; forms carrying data/parse text redact it.
	{
		[]state.LogLine{{
			Content:  "jsonpath item method .string() can only be applied to a boolean, string, numeric, or datetime value",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "invalid JSON_TABLE specification at character 15",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "argument \"5x\" of jsonpath item method .integer() is invalid for type integer",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "duplicate JSON object key value: \"k\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "trailing junk after numeric literal at or near \"1x\" of jsonpath input at character 10",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SQL_JSON_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SQL_JSON_ERROR,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SQL_JSON_ERROR,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 10,
				ByteEnd:   12,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SQL_JSON_ERROR,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 34,
				ByteEnd:   35,
				Kind:      state.TableDataLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_SQL_JSON_ERROR,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 48,
				ByteEnd:   50,
				Kind:      state.ParsingErrorLogSecret,
			}},
		}},
		nil,
	},
	// Runtime row-level security denials (errcode 42501) get their own classification
	{
		[]state.LogLine{{
			Content:  "new row violates row-level security policy for table \"accounts\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "new row violates row-level security policy \"acct_policy\" for table \"accounts\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "target row violates row-level security policy (USING expression) for table \"accounts\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "query would be affected by row-level security policy for table \"accounts\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ROW_LEVEL_SECURITY_VIOLATION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ROW_LEVEL_SECURITY_VIOLATION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ROW_LEVEL_SECURITY_VIOLATION,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_ROW_LEVEL_SECURITY_VIOLATION,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// "permission denied to <action>" is a permission error (here: a role management command)
	{
		[]state.LogLine{{
			Content:  "permission denied to grant role \"regress_role\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// The WARNING-level "..., skipping it" messages from manual VACUUM/ANALYZE/CLUSTER/REPACK are
	// classified separately from PERMISSION_DENIED (the command succeeds; some relations are skipped).
	{
		[]state.LogLine{{
			Content:  "permission denied to analyze \"my_table\", skipping it",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
		}, {
			Content:  "permission denied to execute REPACK on \"my_table\", skipping it",
			LogLevel: pganalyze_collector.LogLineInformation_WARNING,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_WARNING,
			Classification:     pganalyze_collector.LogLineInformation_SKIPPING_MAINTENANCE_PERMISSION_DENIED,
			Details:            map[string]interface{}{"relation_name": "my_table"},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_WARNING,
			Classification:     pganalyze_collector.LogLineInformation_SKIPPING_MAINTENANCE_PERMISSION_DENIED,
			Details:            map[string]interface{}{"relation_name": "my_table"},
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// permission denied for <object type> <name>, where the object type ("view") was previously unmatched
	{
		[]state.LogLine{{
			Content:  "permission denied for view rw_view1",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// permission denied: "..." is a system catalog, and the bare "permission denied"
	{
		[]state.LogLine{{
			Content:  "permission denied: \"pg_authid\" is a system catalog",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "permission denied",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// "must be owner of ...", "must be able to SET ROLE ...", "must be superuser ..." are privilege errors
	{
		[]state.LogLine{{
			Content:  "must be owner of foreign server s6",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "must be able to SET ROLE \"regress_role\"",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}, {
			Content:  "must be superuser to set ALL TABLES",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PERMISSION_DENIED,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// operator does not exist: unary operators and multi-word type names were previously unmatched
	{
		[]state.LogLine{{
			Content:  "operator does not exist: time with time zone + time with time zone at character 11",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_OPERATOR_DOES_NOT_EXIST,
			ReviewedForSecrets: true,
		}},
		nil,
	},
	// partition constraint violation shares errcode/handling with check constraint violation
	{
		[]state.LogLine{{
			Content:  "new row for relation \"measurement\" violates partition constraint",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Failing row contains (-123).",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_CHECK_CONSTRAINT_VIOLATION,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 22,
				ByteEnd:   26,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "invalid regular expression: quantifier operand invalid",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT regexp_replace('test', '<(?i:test)', '');",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INVALID_REGEXP,
			UUID:               uuid.UUID{1},
			Query:              "SELECT regexp_replace('test', '<(?i:test)', '');",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 48,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "there is no parameter $1 at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT $1;",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_PARAM_MISSING,
			UUID:               uuid.UUID{1},
			Query:              "SELECT $1;",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 10,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "no such savepoint",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "ROLLBACK TO x",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_NO_SUCH_SAVEPOINT,
			UUID:               uuid.UUID{1},
			Query:              "ROLLBACK TO x",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 13,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "unterminated quoted string at or near \"'1\" at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT '1",
			LogLevel: pganalyze_collector.LogLineInformation_QUERY,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_UNTERMINATED_QUOTED_STRING,
			UUID:               uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 39,
				ByteEnd:   41,
				Kind:      state.ParsingErrorLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_QUERY,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 9,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "unterminated quoted identifier at or near \"\"1\" at character 8",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT \"1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_UNTERMINATED_QUOTED_IDENTIFIER,
			UUID:               uuid.UUID{1},
			Query:              "SELECT \"1",
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 43,
				ByteEnd:   45,
				Kind:      state.ParsingErrorLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 9,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "invalid byte sequence for encoding \"UTF8\": 0xd0 0x2e",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INVALID_BYTE_SEQUENCE,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 43,
				ByteEnd:   52,
				Kind:      state.TableDataLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "could not serialize access due to concurrent update",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "SELECT \"1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COULD_NOT_SERIALIZE_REPEATABLE_READ,
			UUID:               uuid.UUID{1},
			Query:              "SELECT \"1",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 9,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "could not serialize access due to read/write dependencies among transactions",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "Reason code: Canceled on identification as a pivot, during write.",
			LogLevel: pganalyze_collector.LogLineInformation_DETAIL,
		}, {
			Content:  "The transaction might succeed if retried.",
			LogLevel: pganalyze_collector.LogLineInformation_HINT,
		}, {
			Content:  "SELECT \"1",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_COULD_NOT_SERIALIZE_SERIALIZABLE,
			UUID:               uuid.UUID{1},
			Query:              "SELECT \"1",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_DETAIL,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_HINT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 9,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content:  "range lower bound must be less than or equal to range upper bound",
			LogLevel: pganalyze_collector.LogLineInformation_ERROR,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "COPY mytable, line 169, column rangecolumn",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "COPY public.mytable(\"rangecolumn\") FROM STDIN BINARY",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_ERROR,
			Classification:     pganalyze_collector.LogLineInformation_INCONSISTENT_RANGE_BOUNDS,
			UUID:               uuid.UUID{1},
			Query:              "COPY public.mytable(\"rangecolumn\") FROM STDIN BINARY",
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 52,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	// auto_explain
	{
		[]state.LogLine{{
			Content: "duration: 2334.085 ms  plan:\n" +
				"	{\n" +
				"	  \"Query Text\": \"SELECT abalance FROM pgbench_accounts WHERE aid = 2262632;\",\n" +
				"	  \"Plan\": {\n" +
				"	    \"Node Type\": \"Index Scan\",\n" +
				"	    \"Parallel Aware\": false,\n" +
				"	    \"Scan Direction\": \"Forward\",\n" +
				"	    \"Index Name\": \"pgbench_accounts_pkey\",\n" +
				"	    \"Relation Name\": \"pgbench_accounts\",\n" +
				"	    \"Schema\": \"public\",\n" +
				"	    \"Alias\": \"pgbench_accounts\",\n" +
				"	    \"Startup Cost\": 0.43,\n" +
				"	    \"Total Cost\": 8.45,\n" +
				"	    \"Plan Rows\": 1,\n" +
				"	    \"Plan Width\": 4,\n" +
				"	    \"Actual Rows\": 1,\n" +
				"	    \"Actual Loops\": 1,\n" +
				"	    \"Output\": [\"abalance\"],\n" +
				"	    \"Index Cond\": \"(pgbench_accounts.aid = 2262632)\",\n" +
				"	    \"Rows Removed by Index Recheck\": 0,\n" +
				"	    \"Shared Hit Blocks\": 4,\n" +
				"	    \"Shared Read Blocks\": 0,\n" +
				"	    \"Shared Dirtied Blocks\": 0,\n" +
				"	    \"Shared Written Blocks\": 0,\n" +
				"	    \"Local Hit Blocks\": 0,\n" +
				"	    \"Local Read Blocks\": 0,\n" +
				"	    \"Local Dirtied Blocks\": 0,\n" +
				"	    \"Local Written Blocks\": 0,\n" +
				"	    \"Temp Read Blocks\": 0,\n" +
				"	    \"Temp Written Blocks\": 0,\n" +
				"	    \"I/O Read Time\": 0.000,\n" +
				"	    \"I/O Write Time\": 0.000\n" +
				"	  },\n" +
				"	  \"Triggers\": [\n" +
				"	  ]\n" +
				"	}\n",
		}},
		[]state.LogLine{{
			Query:              "SELECT abalance FROM pgbench_accounts WHERE aid = 2262632;",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   1025,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "SELECT abalance FROM pgbench_accounts WHERE aid = 2262632;",
			RuntimeMs:     2334.085,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_JSON_EXPLAIN_FORMAT,
			ExplainOutputJSON: &state.ExplainPlanContainer{
				Plan: []byte("{\n" +
					"	    \"Node Type\": \"Index Scan\",\n" +
					"	    \"Parallel Aware\": false,\n" +
					"	    \"Scan Direction\": \"Forward\",\n" +
					"	    \"Index Name\": \"pgbench_accounts_pkey\",\n" +
					"	    \"Relation Name\": \"pgbench_accounts\",\n" +
					"	    \"Schema\": \"public\",\n" +
					"	    \"Alias\": \"pgbench_accounts\",\n" +
					"	    \"Startup Cost\": 0.43,\n" +
					"	    \"Total Cost\": 8.45,\n" +
					"	    \"Plan Rows\": 1,\n" +
					"	    \"Plan Width\": 4,\n" +
					"	    \"Actual Rows\": 1,\n" +
					"	    \"Actual Loops\": 1,\n" +
					"	    \"Output\": [\"abalance\"],\n" +
					"	    \"Index Cond\": \"(pgbench_accounts.aid = 2262632)\",\n" +
					"	    \"Rows Removed by Index Recheck\": 0,\n" +
					"	    \"Shared Hit Blocks\": 4,\n" +
					"	    \"Shared Read Blocks\": 0,\n" +
					"	    \"Shared Dirtied Blocks\": 0,\n" +
					"	    \"Shared Written Blocks\": 0,\n" +
					"	    \"Local Hit Blocks\": 0,\n" +
					"	    \"Local Read Blocks\": 0,\n" +
					"	    \"Local Dirtied Blocks\": 0,\n" +
					"	    \"Local Written Blocks\": 0,\n" +
					"	    \"Temp Read Blocks\": 0,\n" +
					"	    \"Temp Written Blocks\": 0,\n" +
					"	    \"I/O Read Time\": 0.000,\n" +
					"	    \"I/O Write Time\": 0.000\n" +
					"	  }"),
				Triggers: &([]state.ExplainPlanTrigger{}),
			},
		}},
	},
	{
		[]state.LogLine{{
			Content: "duration: 2334.085 ms  plan:\n" +
				"	{\n" +
				"	  \"Query Text\": \"SELECT abalance FROM pgbench_accounts WHERE aid = [Your log message was truncated]",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			Details:            map[string]interface{}{"query_sample_error": "auto_explain output was truncated and can't be parsed as JSON"},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   132,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "duration: 2334.085 ms  plan:\n" +
				"	{\n" +
				"	  \"Query Text\": \"SELECT abalance FROM pgbench_accounts WHERE aid = \n [Your log message was truncated]\n some other log content",
		}},
		[]state.LogLine{{
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			Details:            map[string]interface{}{"query_sample_error": "auto_explain output was truncated and can't be parsed as JSON"},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   158,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
	{
		[]state.LogLine{{
			Content: "duration: 1681.452 ms  plan:\n" +
				"  Query Text: UPDATE pgbench_branches SET bbalance = bbalance + 2656 WHERE bid = 59;\n" +
				"  Update on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=0 loops=1)\n" +
				"    Buffers: shared hit=7\n" +
				"    ->  Index Scan using pgbench_branches_pkey on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=1 loops=1)\n" +
				"          Output: bid, (bbalance + 2656), filler, ctid\n" +
				"          Index Cond: (pgbench_branches.bid = 59)",
		}},
		[]state.LogLine{{
			Query:              "UPDATE pgbench_branches SET bbalance = bbalance + 2656 WHERE bid = 59;",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 31,
				ByteEnd:   474,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "UPDATE pgbench_branches SET bbalance = bbalance + 2656 WHERE bid = 59;",
			RuntimeMs:     1681.452,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_TEXT_EXPLAIN_FORMAT,
			ExplainOutputText: "Update on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=0 loops=1)\n" +
				"    Buffers: shared hit=7\n" +
				"    ->  Index Scan using pgbench_branches_pkey on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=1 loops=1)\n" +
				"          Output: bid, (bbalance + 2656), filler, ctid\n" +
				"          Index Cond: (pgbench_branches.bid = 59)",
		}},
	},
	{
		[]state.LogLine{{
			Content: "duration: 0.006 ms  plan:\n" +
				"\t{\n" +
				"\t  \"Query Text\": \"PREPARE show_values (text, uuid, integer, text) AS SELECT $1, $2, $3, $4;\",\n" +
				"\t  \"Query Parameters\": \"$1 = 'o''clock', $2 = '13f82cb8-a0cf-424e-903a-6f8d7db83191', $3 = '1234', $4 = NULL\",\n" +
				"\t  \"Plan\": {\n" +
				"\t    \"Node Type\": \"Result\",\n" +
				"\t    \"Parallel Aware\": false,\n" +
				"\t    \"Async Capable\": false,\n" +
				"\t    \"Startup Cost\": 0.00,\n" +
				"\t    \"Total Cost\": 0.01,\n" +
				"\t    \"Plan Rows\": 1,\n" +
				"\t    \"Plan Width\": 84\n" +
				"\t  }\n" +
				"\t}\n",
		}},
		[]state.LogLine{{
			Query:              "PREPARE show_values (text, uuid, integer, text) AS SELECT $1, $2, $3, $4;",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 27,
				ByteEnd:   436,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "PREPARE show_values (text, uuid, integer, text) AS SELECT $1, $2, $3, $4;",
			RuntimeMs:     0.006,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_JSON_EXPLAIN_FORMAT,
			Parameters:    []null.String{null.StringFrom("o''clock"), null.StringFrom("13f82cb8-a0cf-424e-903a-6f8d7db83191"), null.StringFrom("1234"), null.NewString("", false)},
			ExplainOutputJSON: &state.ExplainPlanContainer{
				Plan: []byte("{\n" +
					"\t    \"Node Type\": \"Result\",\n" +
					"\t    \"Parallel Aware\": false,\n" +
					"\t    \"Async Capable\": false,\n" +
					"\t    \"Startup Cost\": 0.00,\n" +
					"\t    \"Total Cost\": 0.01,\n" +
					"\t    \"Plan Rows\": 1,\n" +
					"\t    \"Plan Width\": 84\n" +
					"\t  }"),
				QueryParameters: "$1 = 'o''clock', $2 = '13f82cb8-a0cf-424e-903a-6f8d7db83191', $3 = '1234', $4 = NULL",
			},
		}},
	},
	// new lines
	{
		[]state.LogLine{{
			Content: "duration: 1681.452 ms  plan:\n" +
				"\tQuery Text: PREPARE pga_keys (text) AS\n" +
				"\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n" +
				"\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';\n" +
				"\tSeq Scan on api_keys  (cost=0.00..11.93 rows=1 width=132)\n" +
				"\t  Filter: ((access_scope_type = 'organization'::text) AND (organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191'::uuid))",
		}},
		[]state.LogLine{{
			Query:              "PREPARE pga_keys (text) AS\n\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   376,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "PREPARE pga_keys (text) AS\n\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';",
			RuntimeMs:     1681.452,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_TEXT_EXPLAIN_FORMAT,
			ExplainOutputText: "Seq Scan on api_keys  (cost=0.00..11.93 rows=1 width=132)\n" +
				"\t  Filter: ((access_scope_type = 'organization'::text) AND (organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191'::uuid))",
		}},
	},
	// new lines + Query Parameters
	{
		[]state.LogLine{{
			Content: "duration: 1681.452 ms  plan:\n" +
				"\tQuery Text: PREPARE pga_keys (text) AS\n" +
				"\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n" +
				"\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';\n" +
				"\tQuery Parameters: $1 = 'organizati...'\n" +
				"\tSeq Scan on api_keys  (cost=0.00..11.93 rows=1 width=132)\n" +
				"\t  Filter: ((access_scope_type = 'organization'::text) AND (organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191'::uuid))",
		}},
		[]state.LogLine{{
			Query:              "PREPARE pga_keys (text) AS\n\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   416,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "PREPARE pga_keys (text) AS\n\t    SELECT * FROM api_keys WHERE access_scope_type = $1\n\t    AND organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191';",
			RuntimeMs:     1681.452,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_TEXT_EXPLAIN_FORMAT,
			ExplainOutputText: "Seq Scan on api_keys  (cost=0.00..11.93 rows=1 width=132)\n" +
				"\t  Filter: ((access_scope_type = 'organization'::text) AND (organization_id = '13f82cb8-a0cf-424e-903a-6f8d7db83191'::uuid))",
			Parameters: []null.String{null.StringFrom("organizati...")},
		}},
	},
	// pganalyze-collector-identify
	{
		[]state.LogLine{{
			Content:  "pganalyze-collector-identify: server1",
			LogLevel: pganalyze_collector.LogLineInformation_LOG,
			UUID:     uuid.UUID{1},
		}, {
			Content:  "PL/pgSQL function inline_code_block line 2 at RAISE",
			LogLevel: pganalyze_collector.LogLineInformation_CONTEXT,
		}, {
			Content:  "/* pganalyze-collector */ DO $$BEGIN\nRAISE LOG 'pganalyze-collector-identify: server1';\nEND$$;",
			LogLevel: pganalyze_collector.LogLineInformation_STATEMENT,
		}},
		[]state.LogLine{{
			LogLevel:           pganalyze_collector.LogLineInformation_LOG,
			Classification:     pganalyze_collector.LogLineInformation_PGA_COLLECTOR_IDENTIFY,
			UUID:               uuid.UUID{1},
			Query:              "/* pganalyze-collector */ DO $$BEGIN\nRAISE LOG 'pganalyze-collector-identify: server1';\nEND$$;",
			Details:            map[string]interface{}{"config_section": "server1"},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   37,
				Kind:      state.UnidentifiedLogSecret,
			}},
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_CONTEXT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
		}, {
			LogLevel:           pganalyze_collector.LogLineInformation_STATEMENT,
			ParentUUID:         uuid.UUID{1},
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteEnd: 94,
				Kind:    state.StatementTextLogSecret,
			}},
		}},
		nil,
	},
}

func TestAnalyzeLogLines(t *testing.T) {
	for _, pair := range tests {
		l, s := logs.AnalyzeLogLines(pair.logLinesIn)
		for idx := range l {
			l[idx].Content = ""
		}

		cfg := pretty.CompareConfig
		cfg.SkipZeroFields = true

		if diff := cfg.Compare(pair.logLinesOut, l); diff != "" {
			t.Errorf("For %v: log lines diff: (-want +got)\n%s", pair.logLinesIn, diff)
		}
		if diff := cfg.Compare(pair.samplesOut, s); diff != "" {
			t.Errorf("For %v: query samples diff: (-want +got)\n%s", pair.samplesOut, diff)
		}

		for idx, line := range pair.logLinesOut {
			if !line.ReviewedForSecrets && line.LogLevel != pganalyze_collector.LogLineInformation_STATEMENT && line.LogLevel != pganalyze_collector.LogLineInformation_QUERY {
				t.Errorf("Missing secret review for:\n%s %s\n", pair.logLinesIn[idx].LogLevel, pair.logLinesIn[idx].Content)
			}
		}
	}
}

var testsHeroku = []testpair{
	// Heroku text explain + new line in Query Text (due to the query being too long)
	{
		[]state.LogLine{{
			Content: "duration: 1681.452 ms  plan:\n" +
				"\tQuery Text: UPDATE pgbench_branches SET bbalance = bbalance +\n 2656 WHERE bid = 59;\n" +
				"\tUpdate on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=0 loops=1)\n" +
				"\t  Buffers: shared hit=7\n" +
				"\t  ->  Index Scan using pgbench_branches_pkey on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=1 loops=1)\n" +
				"\t        Output: bid, (bbalance + 2656), filler, ctid\n" +
				"\t        Index Cond: (pgbench_branches.bid = 59)",
		}},
		[]state.LogLine{{
			Query:              "UPDATE pgbench_branches SET bbalance = bbalance +\n 2656 WHERE bid = 59;",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   469,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "UPDATE pgbench_branches SET bbalance = bbalance +\n 2656 WHERE bid = 59;",
			RuntimeMs:     1681.452,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_TEXT_EXPLAIN_FORMAT,
			ExplainOutputText: "Update on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=0 loops=1)\n" +
				"\t  Buffers: shared hit=7\n" +
				"\t  ->  Index Scan using pgbench_branches_pkey on public.pgbench_branches  (cost=0.27..8.29 rows=1 width=370) (actual rows=1 loops=1)\n" +
				"\t        Output: bid, (bbalance + 2656), filler, ctid\n" +
				"\t        Index Cond: (pgbench_branches.bid = 59)",
		}},
	},
	// auto_explain, Heroku JSON format + Query Text with new line as \n
	{
		[]state.LogLine{{
			Content: "duration: 2334.085 ms  plan:\n" +
				"	{\n" +
				"	  \"Query Text\": \"SELECT abalance \\n\nFROM pgbench_accounts WHERE aid = 2262632;\",\n" +
				"	  \"Plan\": {\n" +
				"	    \"Node Type\": \"Index Scan\",\n" +
				"	    \"Parallel Aware\": false,\n" +
				"	    \"Scan Direction\": \"Forward\",\n" +
				"	    \"Index Name\": \"pgbench_accounts_pkey\",\n" +
				"	    \"Relation Name\": \"pgbench_accounts\",\n" +
				"	    \"Schema\": \"public\",\n" +
				"	    \"Alias\": \"pgbench_accounts\",\n" +
				"	    \"Startup Cost\": 0.43,\n" +
				"	    \"Total Cost\": 8.45,\n" +
				"	    \"Plan Rows\": 1,\n" +
				"	    \"Plan Width\": 4,\n" +
				"	    \"Actual Rows\": 1,\n" +
				"	    \"Actual Loops\": 1,\n" +
				"	    \"Output\": [\"abalance\"],\n" +
				"	    \"Index Cond\": \"(pgbench_accounts.aid = 2262632)\",\n" +
				"	    \"Rows Removed by Index Recheck\": 0,\n" +
				"	    \"Shared Hit Blocks\": 4,\n" +
				"	    \"Shared Read Blocks\": 0,\n" +
				"	    \"Shared Dirtied Blocks\": 0,\n" +
				"	    \"Shared Written Blocks\": 0,\n" +
				"	    \"Local Hit Blocks\": 0,\n" +
				"	    \"Local Read Blocks\": 0,\n" +
				"	    \"Local Dirtied Blocks\": 0,\n" +
				"	    \"Local Written Blocks\": 0,\n" +
				"	    \"Temp Read Blocks\": 0,\n" +
				"	    \"Temp Written Blocks\": 0,\n" +
				"	    \"I/O Read Time\": 0.000,\n" +
				"	    \"I/O Write Time\": 0.000\n" +
				"	  },\n" +
				"	  \"Triggers\": [\n" +
				"	  ]\n" +
				"	}\n",
		}},
		[]state.LogLine{{
			Query:              "SELECT abalance \n FROM pgbench_accounts WHERE aid = 2262632;",
			Classification:     pganalyze_collector.LogLineInformation_STATEMENT_AUTO_EXPLAIN,
			ReviewedForSecrets: true,
			SecretMarkers: []state.LogSecretMarker{{
				ByteStart: 30,
				ByteEnd:   1028,
				Kind:      state.StatementTextLogSecret,
			}},
		}},
		[]state.PostgresQuerySample{{
			Query:         "SELECT abalance \n FROM pgbench_accounts WHERE aid = 2262632;",
			RuntimeMs:     2334.085,
			HasExplain:    true,
			ExplainSource: pganalyze_collector.QuerySample_AUTO_EXPLAIN_EXPLAIN_SOURCE,
			ExplainFormat: pganalyze_collector.QuerySample_JSON_EXPLAIN_FORMAT,
			ExplainOutputJSON: &state.ExplainPlanContainer{
				Plan: []byte("{\n" +
					"	    \"Node Type\": \"Index Scan\",\n" +
					"	    \"Parallel Aware\": false,\n" +
					"	    \"Scan Direction\": \"Forward\",\n" +
					"	    \"Index Name\": \"pgbench_accounts_pkey\",\n" +
					"	    \"Relation Name\": \"pgbench_accounts\",\n" +
					"	    \"Schema\": \"public\",\n" +
					"	    \"Alias\": \"pgbench_accounts\",\n" +
					"	    \"Startup Cost\": 0.43,\n" +
					"	    \"Total Cost\": 8.45,\n" +
					"	    \"Plan Rows\": 1,\n" +
					"	    \"Plan Width\": 4,\n" +
					"	    \"Actual Rows\": 1,\n" +
					"	    \"Actual Loops\": 1,\n" +
					"	    \"Output\": [\"abalance\"],\n" +
					"	    \"Index Cond\": \"(pgbench_accounts.aid = 2262632)\",\n" +
					"	    \"Rows Removed by Index Recheck\": 0,\n" +
					"	    \"Shared Hit Blocks\": 4,\n" +
					"	    \"Shared Read Blocks\": 0,\n" +
					"	    \"Shared Dirtied Blocks\": 0,\n" +
					"	    \"Shared Written Blocks\": 0,\n" +
					"	    \"Local Hit Blocks\": 0,\n" +
					"	    \"Local Read Blocks\": 0,\n" +
					"	    \"Local Dirtied Blocks\": 0,\n" +
					"	    \"Local Written Blocks\": 0,\n" +
					"	    \"Temp Read Blocks\": 0,\n" +
					"	    \"Temp Written Blocks\": 0,\n" +
					"	    \"I/O Read Time\": 0.000,\n" +
					"	    \"I/O Write Time\": 0.000\n" +
					"	  }"),
				Triggers: &([]state.ExplainPlanTrigger{}),
			},
		}},
	},
}

func TestAnalyzeLogLinesHeroku(t *testing.T) {
	t.Setenv("DYNO", "dummy")
	t.Setenv("PORT", "dummy")
	for _, pair := range testsHeroku {
		l, s := logs.AnalyzeLogLines(pair.logLinesIn)
		for idx := range l {
			l[idx].Content = ""
		}

		cfg := pretty.CompareConfig
		cfg.SkipZeroFields = true

		if diff := cfg.Compare(pair.logLinesOut, l); diff != "" {
			t.Errorf("For %v: log lines diff: (-want +got)\n%s", pair.logLinesIn, diff)
		}
		if diff := cfg.Compare(pair.samplesOut, s); diff != "" {
			t.Errorf("For %v: query samples diff: (-want +got)\n%s", pair.samplesOut, diff)
		}

		for idx, line := range pair.logLinesOut {
			if !line.ReviewedForSecrets && line.LogLevel != pganalyze_collector.LogLineInformation_STATEMENT && line.LogLevel != pganalyze_collector.LogLineInformation_QUERY {
				t.Errorf("Missing secret review for:\n%s %s\n", pair.logLinesIn[idx].LogLevel, pair.logLinesIn[idx].Content)
			}
		}
	}
}

// Log analysis groups the lines by backend PID to get the right context, but callers
// depend on getting them back in the order they passed them in: the byte offsets, and with
// them the log file's byte_size, only describe the file as long as the order holds.
func TestAnalyzeLogLinesPreservesOrder(t *testing.T) {
	lineCount := 16
	var logLinesIn []state.LogLine
	var byteStart int64
	for idx := range lineCount {
		content := fmt.Sprintf("duplicate key value violates unique constraint \"index_%d\"\n", idx)
		logLinesIn = append(logLinesIn, state.LogLine{
			Content:    content,
			LogLevel:   pganalyze_collector.LogLineInformation_ERROR,
			BackendPid: int32(1000 + idx), // one backend per line, to maximize regrouping
			ByteStart:  byteStart,
			ByteEnd:    byteStart + int64(len(content)),
		})
		byteStart += int64(len(content))
	}

	logLinesOut, _ := logs.AnalyzeLogLines(logLinesIn)

	if len(logLinesOut) != lineCount {
		t.Fatalf("expected %d log lines, got %d", lineCount, len(logLinesOut))
	}
	for idx, logLine := range logLinesOut {
		if logLine.ByteStart != logLinesIn[idx].ByteStart {
			t.Errorf("log line %d out of order: expected byte_start %d, got %d", idx, logLinesIn[idx].ByteStart, logLine.ByteStart)
		}
	}
}
