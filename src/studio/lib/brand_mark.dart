import 'package:flutter/material.dart';

import 'theme.dart';

/// 品牌标识：圆角方块 + 用户轮廓，与 Lite 的 BrandMark 同形。
class BrandMark extends StatelessWidget {
  const BrandMark({super.key, this.size = 32});

  final double size;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      label: '量潮账号',
      image: true,
      child: SizedBox(
        width: size,
        height: size,
        child: CustomPaint(painter: _BrandMarkPainter()),
      ),
    );
  }
}

class _BrandMarkPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final scale = size.width / 32;
    final background = Paint()..color = AppColors.accent;
    canvas.drawRRect(
      RRect.fromRectAndRadius(Offset.zero & size, Radius.circular(9 * scale)),
      background,
    );

    final stroke = Paint()
      ..color = Colors.white
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2 * scale
      ..strokeCap = StrokeCap.round;

    canvas.drawCircle(Offset(16 * scale, 12.5 * scale), 4.2 * scale, stroke);
    final path = Path()
      ..moveTo(8 * scale, 25 * scale)
      ..cubicTo(
        9.3 * scale,
        20.4 * scale,
        12.6 * scale,
        18 * scale,
        16 * scale,
        18 * scale,
      )
      ..cubicTo(
        19.4 * scale,
        18 * scale,
        22.7 * scale,
        20.4 * scale,
        24 * scale,
        25 * scale,
      );
    canvas.drawPath(path, stroke);
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}
