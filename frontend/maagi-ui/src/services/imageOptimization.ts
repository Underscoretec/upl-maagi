/**
 * Image Optimization Service
 * Handles image compression, resizing, and thumbnail generation
 */

export interface ImageOptimizationOptions {
  maxWidth?: number
  maxHeight?: number
  quality?: number
  format?: 'jpeg' | 'webp' | 'png'
  maintainAspectRatio?: boolean
}

export interface ThumbnailOptions {
  width?: number
  height?: number
  quality?: number
  format?: 'jpeg' | 'webp' | 'png'
}

export interface OptimizedImage {
  originalFile: File
  optimizedBlob: Blob
  optimizedUrl: string
  thumbnailBlob?: Blob
  thumbnailUrl?: string
  originalSize: number
  optimizedSize: number
  compressionRatio: number
  dimensions: {
    width: number
    height: number
  }
}

export class ImageOptimizationService {
  private static canvas: HTMLCanvasElement | null = null
  private static ctx: CanvasRenderingContext2D | null = null

  private static getCanvas(): { canvas: HTMLCanvasElement; ctx: CanvasRenderingContext2D } {
    if (!this.canvas) {
      this.canvas = document.createElement('canvas')
      this.ctx = this.canvas.getContext('2d')!
    }
    return { canvas: this.canvas, ctx: this.ctx! }
  }

  /**
   * Load an image file and return HTMLImageElement
   */
  private static loadImage(file: File): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
      const img = new Image()
      img.onload = () => resolve(img)
      img.onerror = () => reject(new Error(`Failed to load image: ${file.name}`))
      img.src = URL.createObjectURL(file)
    })
  }

  /**
   * Calculate optimal dimensions based on constraints
   */
  private static calculateDimensions(
    originalWidth: number,
    originalHeight: number,
    maxWidth?: number,
    maxHeight?: number,
    maintainAspectRatio = true
  ): { width: number; height: number } {
    if (!maxWidth && !maxHeight) {
      return { width: originalWidth, height: originalHeight }
    }

    if (!maintainAspectRatio) {
      return {
        width: maxWidth || originalWidth,
        height: maxHeight || originalHeight
      }
    }

    const aspectRatio = originalWidth / originalHeight

    let targetWidth = maxWidth || originalWidth
    let targetHeight = maxHeight || originalHeight

    if (maxWidth && maxHeight) {
      if (targetWidth / targetHeight > aspectRatio) {
        targetWidth = targetHeight * aspectRatio
      } else {
        targetHeight = targetWidth / aspectRatio
      }
    } else if (maxWidth) {
      targetHeight = targetWidth / aspectRatio
    } else if (maxHeight) {
      targetWidth = targetHeight * aspectRatio
    }

    return {
      width: Math.round(targetWidth),
      height: Math.round(targetHeight)
    }
  }

  /**
   * Optimize a single image file
   */
  static async optimizeImage(
    file: File,
    options: ImageOptimizationOptions = {}
  ): Promise<OptimizedImage> {
    const {
      maxWidth = 1920,
      maxHeight = 1080,
      quality = 0.8,
      format = 'jpeg',
      maintainAspectRatio = true
    } = options

    try {
      const img = await this.loadImage(file)
      const { canvas, ctx } = this.getCanvas()

      // Calculate optimal dimensions
      const dimensions = this.calculateDimensions(
        img.naturalWidth,
        img.naturalHeight,
        maxWidth,
        maxHeight,
        maintainAspectRatio
      )

      // Set canvas size
      canvas.width = dimensions.width
      canvas.height = dimensions.height

      // Clear canvas and draw image
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      ctx.drawImage(img, 0, 0, dimensions.width, dimensions.height)

      // Convert to blob
      const optimizedBlob = await new Promise<Blob>((resolve, reject) => {
        canvas.toBlob(
          (blob) => {
            if (blob) resolve(blob)
            else reject(new Error('Failed to optimize image'))
          },
          `image/${format}`,
          quality
        )
      })

      // Cleanup
      URL.revokeObjectURL(img.src)

      const compressionRatio = ((file.size - optimizedBlob.size) / file.size) * 100

      return {
        originalFile: file,
        optimizedBlob,
        optimizedUrl: URL.createObjectURL(optimizedBlob),
        originalSize: file.size,
        optimizedSize: optimizedBlob.size,
        compressionRatio,
        dimensions
      }
    } catch (error) {
      throw new Error(`Image optimization failed: ${error instanceof Error ? error.message : 'Unknown error'}`)
    }
  }

  /**
   * Generate thumbnail for an image
   */
  static async generateThumbnail(
    file: File,
    options: ThumbnailOptions = {}
  ): Promise<{ blob: Blob; url: string; dimensions: { width: number; height: number } }> {
    const {
      width = 300,
      height = 300,
      quality = 0.8,
      format = 'jpeg'
    } = options

    try {
      const img = await this.loadImage(file)
      const { canvas, ctx } = this.getCanvas()

      // Calculate thumbnail dimensions (square crop from center)
      const sourceSize = Math.min(img.naturalWidth, img.naturalHeight)
      const sourceX = (img.naturalWidth - sourceSize) / 2
      const sourceY = (img.naturalHeight - sourceSize) / 2

      // Set canvas size
      canvas.width = width
      canvas.height = height

      // Clear canvas and draw cropped image
      ctx.clearRect(0, 0, canvas.width, canvas.height)
      ctx.drawImage(
        img,
        sourceX, sourceY, sourceSize, sourceSize, // Source rectangle
        0, 0, width, height // Destination rectangle
      )

      // Convert to blob
      const thumbnailBlob = await new Promise<Blob>((resolve, reject) => {
        canvas.toBlob(
          (blob) => {
            if (blob) resolve(blob)
            else reject(new Error('Failed to generate thumbnail'))
          },
          `image/${format}`,
          quality
        )
      })

      // Cleanup
      URL.revokeObjectURL(img.src)

      return {
        blob: thumbnailBlob,
        url: URL.createObjectURL(thumbnailBlob),
        dimensions: { width, height }
      }
    } catch (error) {
      throw new Error(`Thumbnail generation failed: ${error instanceof Error ? error.message : 'Unknown error'}`)
    }
  }

  /**
   * Optimize image with thumbnail generation
   */
  static async optimizeWithThumbnail(
    file: File,
    optimizationOptions: ImageOptimizationOptions = {},
    thumbnailOptions: ThumbnailOptions = {}
  ): Promise<OptimizedImage> {
    try {
      // Generate optimized image
      const optimizedResult = await this.optimizeImage(file, optimizationOptions)

      // Generate thumbnail
      const thumbnailResult = await this.generateThumbnail(file, thumbnailOptions)

      return {
        ...optimizedResult,
        thumbnailBlob: thumbnailResult.blob,
        thumbnailUrl: thumbnailResult.url
      }
    } catch (error) {
      throw new Error(`Image processing failed: ${error instanceof Error ? error.message : 'Unknown error'}`)
    }
  }

  /**
   * Get image file information
   */
  static async getImageInfo(file: File): Promise<{
    width: number
    height: number
    size: number
    type: string
    aspectRatio: number
  }> {
    try {
      const img = await this.loadImage(file)
      
      const info = {
        width: img.naturalWidth,
        height: img.naturalHeight,
        size: file.size,
        type: file.type,
        aspectRatio: img.naturalWidth / img.naturalHeight
      }

      // Cleanup
      URL.revokeObjectURL(img.src)

      return info
    } catch (error) {
      throw new Error(`Failed to get image info: ${error instanceof Error ? error.message : 'Unknown error'}`)
    }
  }

  /**
   * Check if file is a supported image format
   */
  static isImageFile(file: File): boolean {
    return file.type.startsWith('image/') && 
           ['image/jpeg', 'image/png', 'image/webp', 'image/gif'].includes(file.type)
  }

  /**
   * Format file size for display
   */
  static formatFileSize(bytes: number): string {
    const sizes = ['Bytes', 'KB', 'MB', 'GB']
    if (bytes === 0) return '0 Bytes'
    const i = Math.floor(Math.log(bytes) / Math.log(1024))
    return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
  }

  /**
   * Cleanup URLs to prevent memory leaks
   */
  static cleanupUrl(url: string): void {
    if (url.startsWith('blob:')) {
      URL.revokeObjectURL(url)
    }
  }

  /**
   * Cleanup multiple URLs
   */
  static cleanupUrls(urls: string[]): void {
    urls.forEach(url => this.cleanupUrl(url))
  }
}

export default ImageOptimizationService