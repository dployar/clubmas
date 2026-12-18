# Fiabilidad de despliegue con Nginx

## Síntoma

Tras recrear el contenedor `app`, Nginx devolvía HTTP 502 hasta que se recargaba
manualmente. El upstream apuntaba a la IP interna anterior del contenedor.

## Causa raíz

- `proxy_pass` con variable y `resolver 127.0.0.11 valid=10s` resuelve el nombre
  en tiempo de petición, pero Nginx conserva respuestas DNS en caché y, en una
  secuencia de recreaciones encadenadas (despliegue + rollback), puede seguir
  usando una IP ya retirada.
- El script de despliegue verificaba el health check público inmediatamente
  después de `docker compose up`, sin recargar Nginx ni comprobar el upstream.
- Un 502 transitorio se interpretaba como fallo definitivo y disparaba el
  rollback.

## Solución

1. **Upstream dinámico** en `docker/nginx.production.conf.template`:

   ```nginx
   resolver 127.0.0.11 valid=10s ipv6=off;

   upstream nonify_app {
       zone nonify_app 64k;
       server app:8000 resolve;
   }
   ```

   `resolve` requiere Nginx >= 1.27.3 y el bloque `zone`. La imagen usada es
   `nginx:1.28-alpine`.

2. **Script `deploy-production.sh`:**
   - Espera la app con `up -d --wait --wait-timeout 120` (con detección de
     soporte del flag y fallback).
   - Verifica `/up` dentro de la app.
   - **Fuerza la recreación de Nginx**: la plantilla está bind-mounted y el
     entrypoint solo la renderiza al arrancar; sin recrear, `nginx -t` validaría
     la configuración vieja.
   - Ejecuta `nginx -t` mostrando el error real si falla, y recarga.
   - Sondea Nginx localmente con `curl --resolve <host>:443:127.0.0.1` (SNI
     correcto y upstream de Nginx real), con reintentos acotados porque la
     recarga es asíncrona.
   - Usa **solo `/up`** como compuerta; `/` y `/login` se informan sin disparar
     rollback.
   - El rollback restaura la configuración, levanta la versión previa, recrea
     Nginx, lo valida/recarga y comprueba `/up`.

No se usan sleeps arbitrarios como solución principal: los reintentos son
acotados y solo esperan una condición verificable.

## Pruebas

- `nginx -t` con la plantilla renderizada: OK.
- Arnés aislado (Docker network propia, Nginx 1.28, backend `app` recreado):
  la configuración nueva recuperó el servicio en 0,3 s y no registró 502
  posteriores a la ventana de arranque del backend.
- La recreación simple no reprodujo el 502 de producción; el caso real ocurrió
  con recreaciones encadenadas. Por eso la recarga explícita y la verificación
  del upstream son la garantía determinista.
- No se ejecutaron pruebas destructivas en producción.

## Rollback

El script conserva `compose.env.previous` y la imagen anterior. Si el
despliegue falla de forma real, restaura la configuración, levanta la versión
previa y recarga Nginx. El rollback de esquema de base de datos sigue el
procedimiento de restauración aislada documentado.

## Limitaciones

Con una sola instancia de app no se promete cero interrupción: la recreación del
contenedor implica una ventana breve de indisponibilidad. La corrección la
minimiza y la mide, no la elimina.
