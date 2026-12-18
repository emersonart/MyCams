/// Authenticated MyCams user account.
class User {
  const User({
    required this.id,
    required this.username,
    required this.displayName,
    required this.role,
    required this.totpEnabled,
  });

  final int id;
  final String username;
  final String displayName;
  final String role;
  final bool totpEnabled;

  bool get isAdmin => role == 'admin';

  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: (json['id'] as num?)?.toInt() ?? 0,
      username: json['username'] as String? ?? '',
      displayName: json['displayName'] as String? ?? '',
      role: json['role'] as String? ?? 'viewer',
      totpEnabled: json['totpEnabled'] as bool? ?? false,
    );
  }
}
