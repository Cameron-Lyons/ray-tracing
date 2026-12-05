# Ray tracing

This Go ray tracer implements [Ray Tracing in One Weekend](https://raytracing.github.io/), [Ray Tracing: The Next Week](https://raytracing.github.io/books/RayTracingTheNextWeek.html), and [Ray Tracing: The Rest of Your Life](https://raytracing.github.io/books/RayTracingTheRestOfYourLife.html).

## Features

- Materials include Lambertian diffuse, reflective metal with configurable fuzz, refractive dielectric glass, diffuse area lights, and isotropic volume scattering.
- Textures include solid colors, 3D checkerboards, Perlin noise turbulence, and PNG images.
- Shapes include spheres, moving spheres, axis-aligned rectangles, and boxes.
- The camera supports configurable vertical field of view, depth of field, and motion blur.
- Constant-density media render volumetric smoke and fog.
- A bounding volume hierarchy (BVH) groups scene objects in axis-aligned boxes to skip non-intersecting subtrees.
- Geometry transforms support translation, Y-axis rotation, and face flipping.
- Importance sampling combines a cosine-weighted hemisphere probability density function (PDF) with direct light sampling in a 50/50 mixture PDF.
- Rendering runs one goroutine per scanline and applies gamma 2 correction.

## Scenes

Set the `scene` variable in `display_image.go` to choose one of three built-in scenes:

1. **Random scene.** A checkerboard ground has scattered small moving diffuse, metal, and glass spheres around three large spheres of glass, Perlin noise, and smooth metal.
2. **Cornell box.** An overhead area light illuminates two rotated diffuse boxes with direct light importance sampling. This scene is the default.
3. **Cornell smoke.** Dark and light constant-density media replace the two rotated boxes under a wider overhead light.

## Building and running

```
go build -o raytracer .
./raytracer
```

The program writes the rendered image to `output.png`.
