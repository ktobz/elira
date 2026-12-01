import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

/// Warm Editorial Luxury design tokens. Every colour, radius and text style in
/// the app must come from here — a lint rule in production CI blocks hard-coded
/// hex values outside this file.
class Tokens {
  static const surface = Color(0xFFFCF9F4);
  static const surfaceCard = Colors.white;
  static const stone = Color(0xFFDCDAD5);
  static const stoneSoft = Color(0xFFE6E2DC);
  static const ink = Color(0xFF1C1613);
  static const taupe = Color(0xFF8E827A);
  static const accent = Color(0xFFB85827);
  static const accentHover = Color(0xFF9C481E);
  static const olive = Color(0xFF5A6B4E);
  static const oliveSurface = Color(0xFFE8EDE3);
  static const error = Color(0xFFA33B26);
  static const ivory = Color(0xFFFFFDF9);

  static const radiusChip = 4.0;
  static const radiusInput = 8.0;
  static const radiusCard = 16.0;
  static const radiusModal = 24.0;
  static const radiusPill = 999.0;

  static const spaceXs = 4.0;
  static const spaceSm = 8.0;
  static const spaceMd = 16.0;
  static const spaceLg = 24.0;
  static const spaceXl = 32.0;

  static const hairline = 1.0;

  static ThemeData theme() {
    final base = ThemeData(useMaterial3: true, brightness: Brightness.light);
    final text = GoogleFonts.interTextTheme(base.textTheme).copyWith(
      displayLarge: GoogleFonts.playfairDisplay(
        fontSize: 38,
        height: 1.18,
        letterSpacing: -0.5,
        fontWeight: FontWeight.w600,
        color: ink,
      ),
      displayMedium: GoogleFonts.playfairDisplay(
        fontSize: 32,
        height: 1.2,
        letterSpacing: -0.5,
        fontWeight: FontWeight.w600,
        color: ink,
      ),
      titleLarge: GoogleFonts.playfairDisplay(
        fontSize: 22,
        height: 1.27,
        fontWeight: FontWeight.w600,
        color: ink,
      ),
      titleMedium: GoogleFonts.playfairDisplay(
        fontSize: 18,
        height: 1.3,
        fontWeight: FontWeight.w500,
        color: ink,
      ),
      bodyLarge: GoogleFonts.inter(fontSize: 15, height: 1.46, color: ink),
      bodyMedium: GoogleFonts.inter(fontSize: 14, height: 1.43, color: ink),
      bodySmall: GoogleFonts.inter(fontSize: 12, height: 1.33, color: taupe),
      labelLarge: GoogleFonts.inter(
        fontSize: 13,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.2,
        color: ink,
      ),
      labelSmall: GoogleFonts.inter(
        fontSize: 11,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.5,
        color: taupe,
      ),
    );

    return base.copyWith(
      scaffoldBackgroundColor: surface,
      colorScheme: ColorScheme.fromSeed(
        seedColor: accent,
        brightness: Brightness.light,
        primary: accent,
        onPrimary: ivory,
        surface: surface,
        onSurface: ink,
        error: error,
      ),
      textTheme: text,
      dividerTheme: const DividerThemeData(color: stoneSoft, thickness: hairline),
      appBarTheme: AppBarTheme(
        backgroundColor: surface,
        foregroundColor: ink,
        elevation: 0,
        centerTitle: true,
        titleTextStyle: text.titleMedium,
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: surfaceCard,
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(radiusInput),
          borderSide: const BorderSide(color: stone),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(radiusInput),
          borderSide: const BorderSide(color: stone),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(radiusInput),
          borderSide: const BorderSide(color: accent, width: 2),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(radiusInput),
          borderSide: const BorderSide(color: error),
        ),
        labelStyle: text.bodySmall,
        hintStyle: text.bodySmall,
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: FilledButton.styleFrom(
          backgroundColor: accent,
          foregroundColor: ivory,
          minimumSize: const Size.fromHeight(52),
          shape: const StadiumBorder(),
          textStyle: text.labelLarge,
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(foregroundColor: accent),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: ink,
        contentTextStyle: text.bodyMedium?.copyWith(color: ivory),
        behavior: SnackBarBehavior.floating,
      ),
      bottomNavigationBarTheme: const BottomNavigationBarThemeData(
        backgroundColor: surface,
        selectedItemColor: ink,
        unselectedItemColor: taupe,
        type: BottomNavigationBarType.fixed,
      ),
      chipTheme: ChipThemeData(
        backgroundColor: surface,
        side: const BorderSide(color: stone),
        labelStyle: text.bodySmall,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(radiusPill)),
      ),

    );
  }
}
