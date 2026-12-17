# Contract: `/llms.txt`

**Feature**: `017-seo-geo-brand-authority` · **Version**: 1.0 · **Date**: 2026-12-16

## Respuesta

- Status: `200`
- `Content-Type: text/plain; charset=utf-8`
- Sin autenticación, sin sesión, sin `Set-Cookie`.
- `Cache-Control: public, max-age=3600`.

## Estructura mínima

```text
# Nonify

> Nonify es una plataforma paraguaya de beneficios corporativos, fidelización y
> bienestar organizacional que conecta organizaciones, colaboradores y comercios aliados.

## Producto
- Qué es y para quién.
- Relación con Dployar (desarrollador), sin contradicciones.
- Cobertura: Paraguay, español, guaraníes cuando corresponda.

## Páginas oficiales
- [Inicio](https://nonify.app/)
- [Empresas](https://nonify.app/empresas)
- [Comercios](https://nonify.app/comercios)
- [Colaboradores](https://nonify.app/colaboradores)
- [Preguntas frecuentes](https://nonify.app/preguntas-frecuentes)
- [Recursos](https://nonify.app/recursos)
- [Privacidad](https://nonify.app/privacidad)
- [Términos](https://nonify.app/terminos)

## Preguntas frecuentes
- Pregunta: respuesta breve y factual.

## Contacto
- https://nonify.app/ (canal oficial)
- hola@nonify.app
```

## Reglas

1. Todas las afirmaciones deben coincidir con el contenido visible y el schema.
2. Los enlaces son absolutos, canónicos y responden 200 en el momento de la publicación.
3. Las condiciones comerciales solo se incluyen si están aprobadas (30 días de prueba,
   Gs. 150.000 mínimo con 15 colaboradores incluidos, Gs. 10.000 por colaborador adicional,
   10% por pago anual anticipado).
4. No se incluyen datos privados, credenciales, documentación interna, tokens ni datos personales.
5. No se presentan funcionalidades futuras como disponibles.
6. Si una página enlazada no está publicada (compuerta cerrada), se omite del listado.
7. El texto se genera desde las mismas fuentes que la FAQ y la identidad de marca.

## Verificación

```bash
curl -sI https://nonify.app/llms.txt | grep -i content-type
curl -s https://nonify.app/llms.txt
# extraer enlaces y comprobar status
```

Prueba automatizada: cada URL enlazada responde 200; el cuerpo no contiene emails personales,
tokens ni rutas privadas (`/app`, `/admin`, `/organization`, `/merchant`).
