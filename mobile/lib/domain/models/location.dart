/// Physical or remote site grouping cameras and NVRs.
class Location {
  const Location({
    required this.id,
    required this.name,
    required this.slug,
    required this.type,
    required this.notes,
  });

  final int id;
  final String name;
  final String slug;
  final String type;
  final String notes;

  factory Location.fromJson(Map<String, dynamic> json) {
    return Location(
      id: (json['id'] as num?)?.toInt() ?? 0,
      name: json['name'] as String? ?? '',
      slug: json['slug'] as String? ?? '',
      type: json['type'] as String? ?? 'local',
      notes: json['notes'] as String? ?? '',
    );
  }
}
