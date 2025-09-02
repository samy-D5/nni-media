mysql> DESC cities;
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| Field      | Type         | Null | Key | Default           | Extra                                         |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| id         | int          | NO   | PRI | NULL              | auto_increment                                |
| name       | varchar(100) | NO   | UNI | NULL              |                                               |
| created_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+

mysql> DESC areas;
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| Field      | Type         | Null | Key | Default           | Extra                                         |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| id         | int          | NO   | PRI | NULL              | auto_increment                                |
| name       | varchar(100) | NO   |     | NULL              |                                               |
| city_id    | int          | NO   | MUL | NULL              |                                               |
| created_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
5 rows in set (0.002 sec)

mysql> DESC sites;
+------------+---------------+------+-----+-------------------+-----------------------------------------------+
| Field      | Type          | Null | Key | Default           | Extra                                         |
+------------+---------------+------+-----+-------------------+-----------------------------------------------+
| id         | int           | NO   | PRI | NULL              | auto_increment                                |
| name       | varchar(150)  | NO   |     | NULL              |                                               |
| width      | decimal(10,2) | NO   |     | NULL              |                                               |
| height     | decimal(10,2) | NO   |     | NULL              |                                               |
| location   | varchar(255)  | NO   |     | NULL              |                                               |
| facing     | varchar(50)   | YES  |     | NULL              |                                               |
| type       | varchar(50)   | YES  |     | NULL              |                                               |
| traffic    | varchar(100)  | YES  |     | NULL              |                                               |
| area_id    | int           | NO   | MUL | NULL              |                                               |
| city_id    | int           | NO   |     | NULL              |                                               |
| created_at | datetime      | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at | datetime      | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
+------------+---------------+------+-----+-------------------+-----------------------------------------------+

mysql> DESC users;
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| Field      | Type         | Null | Key | Default           | Extra                                         |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+
| id         | int unsigned | NO   | PRI | NULL              | auto_increment                                |
| username   | varchar(100) | NO   | UNI | NULL              |                                               |
| password   | varchar(255) | NO   |     | NULL              |                                               |
| first_name | varchar(100) | YES  |     | NULL              |                                               |
| last_name  | varchar(100) | YES  |     | NULL              |                                               |
| mobile     | varchar(20)  | YES  |     | NULL              |                                               |
| is_active  | tinyint(1)   | YES  |     | 0                 |                                               |
| is_admin   | tinyint(1)   | NO   |     | 0                 |                                               |
| cities     | json         | NO   |     | json_array()      | DEFAULT_GENERATED                             |
| created_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
+------------+--------------+------+-----+-------------------+-----------------------------------------------+

mysql> DESC upload_types;
+-------+--------------+------+-----+---------+----------------+
| Field | Type         | Null | Key | Default | Extra          |
+-------+--------------+------+-----+---------+----------------+
| id    | int unsigned | NO   | PRI | NULL    | auto_increment |
| name  | varchar(100) | NO   | UNI | NULL    |                |
+-------+--------------+------+-----+---------+----------------+

mysql> DESC img_uploads;
+----------------+--------------+------+-----+-------------------+-------------------+
| Field          | Type         | Null | Key | Default           | Extra             |
+----------------+--------------+------+-----+-------------------+-------------------+
| id             | int unsigned | NO   | PRI | NULL              | auto_increment    |
| upload_type_id | int unsigned | NO   |     | NULL              |                   |
| city_id        | int          | NO   |     | NULL              |                   |
| area_id        | int          | NO   |     | NULL              |                   |
| site_id        | int          | NO   |     | NULL              |                   |
| img_url        | varchar(255) | NO   |     | NULL              |                   |
| user_id        | int unsigned | NO   |     | NULL              |                   |
| created_at     | datetime     | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED |
+----------------+--------------+------+-----+-------------------+-------------------+

mysql> DESC tasks
+-------------+-----------------------------+------+-----+-------------------+-----------------------------------------------+
| Field       | Type                        | Null | Key | Default           | Extra                                         |
+-------------+-----------------------------+------+-----+-------------------+-----------------------------------------------+
| id          | int unsigned                | NO   | PRI | NULL              | auto_increment                                |
| title       | varchar(150)                | NO   |     | NULL              |                                               |
| description | text                        | YES  |     | NULL              |                                               |
| city_id     | int                         | NO   |     | NULL              |                                               |
| area_id     | int                         | NO   |     | NULL              |                                               |
| site_id     | int                         | NO   |     | NULL              |                                               |
| user_id     | int unsigned                | NO   |     | NULL              |                                               |
| status      | enum('pending','completed') | NO   |     | pending           |                                               |
| created_at  | datetime                    | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED                             |
| updated_at  | datetime                    | NO   |     | CURRENT_TIMESTAMP | DEFAULT_GENERATED on update CURRENT_TIMESTAMP |
| created_by  | int unsigned                | NO   |     | NULL              |                                               |
+-------------+-----------------------------+------+-----+-------------------+-----------------------------------------------+

