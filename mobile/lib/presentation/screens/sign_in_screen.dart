import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../core/theme/tokens.dart';
import '../../state/providers.dart';
import '../widgets/common.dart';

class SignInScreen extends ConsumerStatefulWidget {
  const SignInScreen({super.key});

  @override
  ConsumerState<SignInScreen> createState() => _SignInScreenState();
}

class _SignInScreenState extends ConsumerState<SignInScreen> {
  final _formKey = GlobalKey<FormState>();
  final _email = TextEditingController();
  final _password = TextEditingController();
  final _birthdate = TextEditingController();
  bool _registering = false;

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    _birthdate.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    final auth = ref.read(authProvider);
    final ok = _registering
        ? await auth.register(
            email: _email.text.trim(),
            password: _password.text,
            birthdate: _birthdate.text.trim(),
          )
        : await auth.signIn(_email.text.trim(), _password.text);
    if (!mounted) return;
    if (ok) {
      context.go(_registering ? '/onboarding' : '/discover');
    }
  }

  @override
  Widget build(BuildContext context) {
    final auth = ref.watch(authProvider);
    final theme = Theme.of(context);

    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 440),
              child: Form(
                key: _formKey,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      'ELIRA',
                      textAlign: TextAlign.center,
                      style: theme.textTheme.displayMedium?.copyWith(letterSpacing: 6),
                    ),
                    const SizedBox(height: 6),
                    Text(
                      'Meet with intention.',
                      textAlign: TextAlign.center,
                      style: theme.textTheme.bodySmall?.copyWith(letterSpacing: 1.2),
                    ),
                    const SizedBox(height: 40),
                    Text(
                      _registering ? 'Create your account' : 'Welcome back',
                      style: theme.textTheme.titleLarge,
                    ),
                    const SizedBox(height: Tokens.spaceMd),
                    TextFormField(
                      controller: _email,
                      keyboardType: TextInputType.emailAddress,
                      textInputAction: TextInputAction.next,
                      decoration: const InputDecoration(labelText: 'Email'),
                      validator: (v) =>
                          (v == null || !v.contains('@')) ? 'Enter a valid email' : null,
                    ),
                    const SizedBox(height: Tokens.spaceSm),
                    TextFormField(
                      controller: _password,
                      obscureText: true,
                      decoration: const InputDecoration(labelText: 'Password'),
                      validator: (v) =>
                          (v == null || v.length < 10) ? 'At least 10 characters' : null,
                    ),
                    if (_registering) ...[
                      const SizedBox(height: Tokens.spaceSm),
                      TextFormField(
                        controller: _birthdate,
                        keyboardType: TextInputType.datetime,
                        decoration: const InputDecoration(
                          labelText: 'Birthdate (YYYY-MM-DD)',
                          helperText: 'You must be 18 or older to join.',
                        ),
                        validator: (v) {
                          final parsed = DateTime.tryParse(v ?? '');
                          if (parsed == null) return 'Use YYYY-MM-DD';
                          final age = DateTime.now().difference(parsed).inDays ~/ 365;
                          if (age < 18) return 'You must be at least 18';
                          return null;
                        },
                      ),
                    ],
                    if (auth.error != null) ...[
                      const SizedBox(height: Tokens.spaceMd),
                      ErrorBanner(message: auth.error!),
                    ],
                    const SizedBox(height: Tokens.spaceLg),
                    PillButton(
                      label: _registering ? 'Create account' : 'Sign in',
                      loading: auth.busy,
                      onPressed: _submit,
                    ),
                    const SizedBox(height: Tokens.spaceMd),
                    TextButton(
                      onPressed: () => setState(() => _registering = !_registering),
                      child: Text(
                        _registering
                            ? 'I already have an account'
                            : 'New here? Create a verified account',
                      ),
                    ),
                    const SizedBox(height: Tokens.spaceLg),
                    Text(
                      'By continuing you agree to our Terms and Privacy Policy. '
                      'ELIRA verifies every member to keep this space safe.',
                      textAlign: TextAlign.center,
                      style: theme.textTheme.bodySmall?.copyWith(fontSize: 11),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
