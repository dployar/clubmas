# Decisión pendiente de VPN administrativa

**Fecha:** 2026-12-21 · **Estado:** sin decidir. No se ejecuta ninguna migración.
**Base:** plan Personal de Tailscale no elegible para uso comercial según la
investigación del propietario (FAQ oficial). No se contrata Standard (USD 8/usuario/
mes) ni se instala Headscale.

## Estado actual (verificado)

- Acceso principal: Tailscale + OpenSSH (`ssh nonify-prod`), servidor
  `nonify-01` (`100.85.243.71`), operador `nonify-operator` (`100.119.130.1`).
- Recuperación: `ssh nonify-prod-recovery` por IP pública restringida a la IP del
  operador (ver `docs/deployment/operations-runbook.md`).
- Contingencia histórica: WireGuard manual, hoy desactivada. Configuración del
  cliente en el equipo del operador (`~/.config/nonify/wg-operator-1.conf`, 0600);
  servidor con `wg-quick@wg0` (`10.8.0.1/24`), peer `operador-1` (`10.8.0.2/32`),
  UDP 51820. La clave privada del cliente no está en el servidor.
- Política restrictiva preparada: `docs/deployment/tailscale-policy.hujson`
  (solo TCP 22 del operador a `tag:nonify-prod`, sin SSH de Tailscale, Funnel,
  Serve, exit nodes ni subnet routing). No aplicada todavía.

## Restricciones

- No contratar Standard ni instalar Headscale en esta fase.
- No migrar sin decisión explícita del propietario.
- Mantener la política restrictiva y el SSH de recuperación durante cualquier cambio.
- Nunca imprimir claves privadas ni subirlas al repositorio.

---

## Alternativa A — Confirmación escrita del proveedor

**Objetivo:** obtener por escrito que el uso previsto (administración SSH de un
servidor comercial por un único operador) es aceptable en el plan Personal.

**Texto sugerido para enviar (en inglés):**

> Subject: Commercial eligibility of Tailscale Personal for server administration
>
> We are a small software business operating one production Linux server. We use
> a Gmail-based tailnet on the Personal plan solely for SSH administration of that
> server (one operator, no exit nodes, no Funnel, no Serve, no subnet routing, no
> customer traffic). Is this internal administrative use permitted under the
> Personal plan? If the Personal plan is not permitted for this use, what is the
> minimum plan required, and is there a single-seat option?
>
> Please confirm in writing whether this use is authorized.

**Qué hacer con la respuesta:**

1. Guardar el correo o ticket completo (remitente, fecha, cabeceras) fuera del
   repositorio, junto a la documentación de licencias del operador.
2. Si la respuesta es afirmativa: aplicar la política restrictiva, registrar la
   confirmación y mantener el plan Personal. Revisar cada renovación o cambio de
   términos.
3. Si la respuesta es negativa o ambigua en 10 días hábiles: pasar a la
   alternativa B.
4. No interpretar el silencio como autorización.

**Ventaja:** conserva el acceso actual sin cambios técnicos.
**Riesgo:** la confirmación puede no llegar o puede ser negativa; el uso comercial
puede quedar en una zona gris mientras tanto.

---

## Alternativa B — Retorno seguro a WireGuard manual

**Objetivo:** volver al túnel propio existente, sin depender de una licencia
comercial, manteniendo la recuperación SSH.

### B.1 Inventario previo (lectura, sin cambios)

```sh
# Equipo del operador
ls -l ~/.config/nonify/wg-operator-1.conf
wg show wg-operator-1 2>/dev/null || true

# Servidor (vía Tailscale o recuperación)
ssh nonify-prod 'sudo wg show wg0 2>/dev/null || true'
ssh nonify-prod 'sudo systemctl status wg-quick@wg0 --no-pager 2>/dev/null || true'
```

Comprobar sin imprimir el contenido del archivo: existe, permisos 0600, `Endpoint`
del servidor vigente, `AllowedIPs` limitado a `10.8.0.0/24` (no `0.0.0.0/0` salvo
que se quiera enrutar todo el tráfico).

### B.2 Habilitar el servidor

Requerido por el propietario/operador con acceso a DigitalOcean y UFW:

1. DigitalOcean → Firewall → permitir `UDP 51820` solo desde la IP estática del
   operador (no desde Internet abierta).
2. En el servidor: `sudo ufw allow from <IP-del-operador> to any port 51820 proto udp`
   y verificar con `sudo ufw status numbered`.
3. `sudo systemctl enable --now wg-quick@wg0` y `sudo wg show wg0` (debe mostrar
   el peer y un handshake reciente tras conectar).

### B.3 Conectar el operador

```sh
wg-quick up wg-operator-1
ping -c 3 10.8.0.1
ssh nonify-prod-vpn 'hostname && uptime'
```

La configuración actual del runbook usa el alias de contingencia
`nonify-prod-vpn` para este túnel.

### B.4 Validación y retiro de Tailscale

Ventana de convivencia (ambos túneles activos):

1. Verificar SSH por WireGuard.
2. Verificar SSH de recuperación pública.
3. Verificar backup, despliegue y acceso a la base por WireGuard.
4. Recién entonces, con autorización del propietario, `tailscale down` en el
   operador y desactivar Tailscale en el servidor.
5. Registrar la fecha, la persona y la evidencia de cada paso.

### B.5 Rollback de la alternativa B

Si WireGuard no autentica: `wg-quick down wg-operator-1` en el operador y volver
a Tailscale (que sigue instalado durante la ventana). En el servidor, dejar
`wg-quick@wg0` activo no impide Tailscale.

**Ventajas:** sin costo de licencia, túnel propio, configuración existente.
**Riesgos:** rotación manual de claves, dependencia de la IP del operador para el
endpoint, NAT/firewall. Mitigación: claves documentadas, SSH de recuperación y
ventana de convivencia.

---

## Recomendación

1. Enviar la consulta de la alternativa A ahora y esperar 10 días hábiles.
2. Si no hay confirmación escrita afirmativa, ejecutar B en una ventana acordada.
3. En cualquier caso, aplicar la política restrictiva y conservar el SSH de
   recuperación.

## Decisión requerida del propietario

- [ ] Enviar la consulta a Tailscale (A).
- [ ] Elegir A o B.
- [ ] Autorizar la ventana de migración y el retiro de Tailscale.
