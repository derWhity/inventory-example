CREATE TABLE IF NOT EXISTS `computers` (
    `mac_address` VARCHAR(10) NOT NULL,
    `name` TEXT NOT NULL,
    `ip_address` VARCHAR(45) NOT NULL, -- Longest: IPv4-mapped IPv6 (0000:0000:0000:0000:0000:ffff:192.168.111.222)
    `employee_abbreviation` VARCHAR(3) NOT NULL DEFAULT '', -- '' equals not assigned
    `description` LONGTEXT NOT NULL DEFAULT ''
);