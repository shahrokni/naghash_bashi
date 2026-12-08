# NaghashBashi 🎨🧑‍🎨
<img width="827" height="476" alt="image" src="https://github.com/user-attachments/assets/35b7fade-ff8f-4980-84d8-ba887160b93f" />

NaghashBashi is a lightweight image processing tool written in Go that transforms raster images into stylized `SVG` artwork.
It uses geometric patterns and halftone techniques to represent image intensity, combining digital image processing with creative coding. 


## Original Image
<img width="330" height="228" alt="f16" src="https://github.com/user-attachments/assets/c48ba6b3-86e6-4e48-8736-659792455980" />

## First
<img width="641" height="440" alt="image" src="https://github.com/user-attachments/assets/5aaa2300-5a86-4218-85c3-5e07201408bc" />

### Configuration 🔧
```yaml
  hallow-circle:
    svg:
      size:
        width: 100
        height: 100
    sampling: 4
    stroke-width: 0.5
    max-radius: 4
    fill: true
    invert: false
```

## Second
<img width="642" height="441" alt="image" src="https://github.com/user-attachments/assets/b41f0e2f-cae4-47ee-8bda-c0babe8c41d3" />

### Configuration 🔧
```yaml
  hallow-circle:
    svg:
      size:
        width: 100
        height: 100
    sampling: 2
    stroke-width: 0.5
    max-radius: 4
    fill: false
    invert: false
```
