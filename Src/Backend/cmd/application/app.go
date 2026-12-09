package application

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/crcaniullan-commits/Tally/docs"
	"github.com/crcaniullan-commits/Tally/internal/auth"
	"github.com/crcaniullan-commits/Tally/internal/bdtx"
	"github.com/crcaniullan-commits/Tally/internal/cache"
	clavesacceso "github.com/crcaniullan-commits/Tally/internal/clavesAcceso"
	"github.com/crcaniullan-commits/Tally/internal/correo"
	"github.com/crcaniullan-commits/Tally/internal/empresas"
	"github.com/crcaniullan-commits/Tally/internal/entorno"
	"github.com/crcaniullan-commits/Tally/internal/errores"
	"github.com/crcaniullan-commits/Tally/internal/excel"
	"github.com/crcaniullan-commits/Tally/internal/intermediario"
	"github.com/crcaniullan-commits/Tally/internal/notificaciones"
	"github.com/crcaniullan-commits/Tally/internal/storage"
	"github.com/crcaniullan-commits/Tally/internal/users"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"go.uber.org/zap"
)

const version = "0.0.1"

type Application struct {
	config Config
	db     *sql.DB
	logger *zap.SugaredLogger
	cache  cache.Cache
}

type Config struct {
	Addr         string
	BD           ConfigBD
	URLAPI       string
	ConfigJWT    ConfigJWT
	ConfigCorreo ConfigCorreo
	AwsConfig    storage.S3Config
}

type ConfigJWT struct {
	Secret string
	Exp    time.Duration
	Iss    string
}

type ConfigBD struct {
	Addr         string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

type ConfigCorreo struct {
	Username string
	Password string
	From     string
}

func NewApplication(cfg Config, db *sql.DB, logger *zap.SugaredLogger, cache cache.Cache) *Application {
	return &Application{
		cfg,
		db,
		logger,
		cache,
	}
}

func (app *Application) Run() error {

	docs.SwaggerInfo.Version = version
	docs.SwaggerInfo.Host = app.config.URLAPI
	docs.SwaggerInfo.BasePath = "/v1"

	buscadorUsuario := users.NuevoBuscadorUsuarioConCache(
		users.NuevoAlmacenUsuarios(app.db),
		app.cache,
	)

	buscadorEmpresa := empresas.NuevoBuscadorEmpresaConCache(
		empresas.NuevoAlmacenEmpresas(app.db),
		app.cache,
	)

	r := chi.NewRouter()

	middl := intermediario.NuevoMiddlewareAutenticacion(
		errores.NuevaRespuestaErrores(app.logger),
		auth.NewJWTAuthenticator(
			app.config.ConfigJWT.Secret,
			app.config.ConfigJWT.Iss,
			app.config.ConfigJWT.Iss,
		),
		buscadorUsuario,
	)

	var smtp remitidorCorreo

	if apikey := entorno.ObtenerCadena("GMAIL_SMTP_PASSWORD", ""); apikey != "" {
		NewSmtp, err := correo.NuevoClienteGmail(
			app.config.ConfigCorreo.Username,
			app.config.ConfigCorreo.Password,
			app.config.ConfigCorreo.From,
		)

		if err != nil {
			app.logger.Errorf("Error configurando SMTP", "error", err)
		}

		smtp = NewSmtp
		app.logger.Infow("SMTP conectado con el correo", "email", app.config.ConfigCorreo.Username)
	} else {
		app.logger.Errorf("Clave de API no configurada - se usará el mock de envío de correos")
		smtp = NuevoRemitenteSimulado()
	}

	transactor := bdtx.NewTransactor(app.db)

	empresaRoute := empresas.InitModule(app.db, app.logger, middl, buscadorEmpresa)
	emMiddl := intermediario.NuevoMiddlewareEmpresa(app.logger, buscadorEmpresa)

	var fileStore excel.FileStorage
	switch entorno.ObtenerCadena("STORAGE_DRIVER", "") {
	case "s3":
		fileStore = storage.NewS3(app.config.AwsConfig)
		app.logger.Infow("S3 conectado correctamente con bucket", "bucket", app.config.AwsConfig.Bucket)
	default:
		fileStore = storage.NewDisk("./data/files")
		app.logger.Errorf("S3 no configurado - se usará la ruta ./data/files en su lugar")
	}

	var pushEnv notificaciones.EnviadorPush
	if entorno.ObtenerBooleano("EXPO_PUSH_MOCK", false) {
		pushEnv = notificaciones.NuevoLogNotifier(app.logger)
		app.logger.Infow("Notificaciones push configuradas en modo mock (consola)")
	} else {
		pushEnv = notificaciones.NuevoClienteExpoPush(nil)
	}

	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(intermediario.MiddlewaresGlobales()...)

	r.Route("/v1", AsignarRutas(r, smtp, transactor, empresaRoute, *emMiddl,
		fileStore, app.db, app.logger, app.config.Addr, app.config.ConfigJWT, middl,
		*buscadorUsuario, pushEnv))

	srv := &http.Server{
		Addr:         app.config.Addr,
		Handler:      r,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 30,
		IdleTimeout:  time.Minute,
	}

	app.logger.Infow("El servidor se inició en http://localhost/", "addr", app.config.Addr)

	return srv.ListenAndServe()
}

type remitenteSimulado struct{}

// remitidorCorreo es lo que el servidor espera del cliente de correo: el envío
// de códigos de activación (claves de acceso) y el de códigos de recuperación
// de contraseña (auth).
type remitidorCorreo interface {
	clavesacceso.SendEmail
	auth.Remitente
}

func NuevoRemitenteSimulado() *remitenteSimulado {
	return &remitenteSimulado{}
}

func (e *remitenteSimulado) SendActivationCode(ctx context.Context, to, code string, expiresAt time.Time) error {
	log.Printf(
		"[MOCK EMAIL] Para: %s | Código: %s | Vence: %s",
		to, code, expiresAt.Format("02/01/2006 15:04"),
	)
	return nil
}

func (e *remitenteSimulado) SendPasswordResetCode(ctx context.Context, to, code string, expiresAt time.Time) error {
	log.Printf(
		"[MOCK EMAIL] Recuperación de contraseña para: %s | Código: %s | Vence: %s",
		to, code, expiresAt.Format("02/01/2006 15:04"),
	)
	return nil
}
