import Foundation
import CoreGraphics
import ImageIO
import UniformTypeIdentifiers

let size = 1024
let outPath = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "icon_1024.png"

let cs = CGColorSpaceCreateDeviceRGB()
let ctx = CGContext(data: nil, width: size, height: size, bitsPerComponent: 8, bytesPerRow: 0,
                    space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!

func color(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat, _ a: CGFloat = 1) -> CGColor {
    CGColor(colorSpace: cs, components: [r, g, b, a])!
}

// Near-black rounded square.
let bgPath = CGPath(roundedRect: CGRect(x: 32, y: 32, width: 960, height: 960),
                    cornerWidth: 220, cornerHeight: 220, transform: nil)
ctx.setFillColor(color(0.062, 0.063, 0.071))
ctx.addPath(bgPath)
ctx.fillPath()

// Two simple opposing arrows.
let ink = color(0.97, 0.965, 0.945)
ctx.setStrokeColor(ink)
ctx.setLineWidth(58)
ctx.setLineCap(.round)
ctx.setLineJoin(.round)

// Right-pointing arrow (upper)
ctx.move(to: CGPoint(x: 300, y: 592))
ctx.addLine(to: CGPoint(x: 700, y: 592))
ctx.strokePath()
ctx.move(to: CGPoint(x: 632, y: 660))
ctx.addLine(to: CGPoint(x: 700, y: 592))
ctx.addLine(to: CGPoint(x: 632, y: 524))
ctx.strokePath()

// Left-pointing arrow (lower)
ctx.move(to: CGPoint(x: 724, y: 432))
ctx.addLine(to: CGPoint(x: 324, y: 432))
ctx.strokePath()
ctx.move(to: CGPoint(x: 392, y: 500))
ctx.addLine(to: CGPoint(x: 324, y: 432))
ctx.addLine(to: CGPoint(x: 392, y: 364))
ctx.strokePath()

// Small warm accent between the arrows.
ctx.setFillColor(color(1.0, 0.42, 0.28))
ctx.fillEllipse(in: CGRect(x: 491, y: 491, width: 42, height: 42))

let image = ctx.makeImage()!
let url = URL(fileURLWithPath: outPath)
let dest = CGImageDestinationCreateWithURL(url as CFURL, UTType.png.identifier as CFString, 1, nil)!
CGImageDestinationAddImage(dest, image, nil)
if !CGImageDestinationFinalize(dest) {
    fputs("failed to write \(outPath)\n", stderr)
    exit(1)
}
print("wrote \(outPath)")
