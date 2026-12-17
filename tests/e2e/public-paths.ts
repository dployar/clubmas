export type PublicPath = {
    path: string;
    name: string;
};

// Rutas públicas siempre disponibles (sin compuerta de publicación).
export const PUBLIC_PATHS: PublicPath[] = [
    { path: '/', name: 'home' },
    { path: '/precios', name: 'precios' },
    { path: '/preguntas-frecuentes', name: 'faq' },
];
