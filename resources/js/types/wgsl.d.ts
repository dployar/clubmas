declare module '*.wgsl' {
    import type { ShaderSource } from '@vgpu/wgsl';

    const shader: ShaderSource;
    export default shader;
}
