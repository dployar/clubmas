# Copia independiente de la clave `age` y prueba de recuperación

**Fecha:** 2026-12-21 · **Estado:** procedimiento preparado; copia **pendiente**.
No existe todavía un destino externo autorizado y no se copió la clave a ningún
servicio.

La clave vive en el equipo del operador: `~/.config/nonify/age.key` (0600).
Sin ella, los backups `*.dump.age` son irrecuperables.

## Reglas

- Nunca enviar la clave por correo, chat, repositorio ni nube sin cifrar.
- Nunca imprimirla en pantalla ni en logs. Solo se muestra el destinatario público.
- La copia debe estar cifrada en reposo (USB con LUKS/VeraCrypt) y en un lugar
  físico distinto del equipo operador.
- No copiar claves automáticamente a servicios externos.
- No rotar la clave sin un plan de re-cifrado de los backups existentes.

## Materiales

1. Un pendrive USB de uso exclusivo para recuperación.
2. Una máquina distinta del equipo operador para la prueba (o un arranque live).
3. El backup `.dump.age` más reciente y su `.manifest`.
4. El cliente `age` y `sha256sum` en ambas máquinas.

## Procedimiento

### 1. Preparar el USB cifrado

```sh
# Identificar el dispositivo con cuidado; el nombre equivocado destruye datos.
lsblk
# Opción LUKS:
sudo cryptsetup luksFormat /dev/sdX
sudo cryptsetup open /dev/sdX nonify-age
sudo mkfs.ext4 /dev/mapper/nonify-age
sudo mkdir -p /mnt/nonify-age
sudo mount /dev/mapper/nonify-age /mnt/nonify-age
sudo chown "$USER" /mnt/nonify-age
```

Para VeraCrypt, crear un volumen cifrado desde la interfaz y montarlo del mismo
modo. La contraseña del USB se guarda solo en la cabeza del propietario o en el
gestor de contraseñas, nunca junto al USB.

### 2. Copiar la clave

```sh
# Verificar el destinatario público (no es secreto) antes de copiar.
age-keygen -y ~/.config/nonify/age.key

install -m 600 ~/.config/nonify/age.key /mnt/nonify-age/nonify-age.key
sha256sum ~/.config/nonify/age.key /mnt/nonify-age/nonify-age.key
```

Los dos hashes deben coincidir. Registrar solo el hash, la fecha y la persona; no
el contenido.

### 3. Desmontar

```sh
sync
sudo umount /mnt/nonify-age
sudo cryptsetup close nonify-age
```

### 4. Probar la recuperación en OTRA máquina

```sh
# Montar el USB en la máquina de prueba.
sudo cryptsetup open /dev/sdX nonify-age
sudo mount /dev/mapper/nonify-age /mnt/nonify-age
chmod 600 /mnt/nonify-age/nonify-age.key

umask 077
age -d -i /mnt/nonify-age/nonify-age.key \
  -o /tmp/nonify-restore.dump \
  /ruta/no-nonify-prod-YYYYMMDDTHHMMSSZ.dump.age

sha256sum /tmp/nonify-restore.dump
# Comparar con plaintext_sha256 del archivo .manifest correspondiente.
```

Si coincide, el backup es recuperable con la copia de la clave. Opcionalmente:

```sh
pg_restore --list /tmp/nonify-restore.dump | head
NONIFY_PG_CLIENT_IMAGE=postgres:18-alpine \
DATABASE_DIRECT_URL=<postgres-18-desechable> \
  sh docker/scripts/postgres.sh restore /tmp/nonify-restore.dump restore_verificacion
```

Verificar tablas, filas y restricciones contra el manifiesto antes de considerar
la prueba exitosa.

### 5. Limpiar

```sh
shred -u /tmp/nonify-restore.dump
sudo umount /mnt/nonify-age
sudo cryptsetup close nonify-age
```

### 6. Registrar y guardar

- Registrar: fecha, persona, hash de la clave, backup usado, resultado del hash.
- Guardar el USB en un lugar físico seguro, separado del equipo operador.
- Actualizar `scripts/backup/README.md` o este documento solo con el estado
  (“copia realizada y verificada”), nunca con secretos.

## Verificación de la automatización existente

- La tarea diaria se conserva; no se cambia la retención ni se eliminan backups.
- Comprobar frescura: el `.dump.age` más reciente no debe superar 48 h. La tarea
  escribe `BACKUP_STALE.txt` si el backup está viejo.
- Si Windows está apagado, la tarea programada se ejecuta al volver a estar
  disponible (Programador de tareas de Windows invocando WSL).

## Checklist

- [ ] USB cifrado preparado y etiquetado.
- [ ] Clave copiada con hash verificado.
- [ ] Descifrado probado en otra máquina.
- [ ] Hash del dump restaurado igual al manifiesto.
- [ ] Restauración en base desechable (si se aprobó).
- [ ] Archivos temporales destruidos.
- [ ] USB guardado fuera del sitio.
- [ ] Registro sin secretos completado.
