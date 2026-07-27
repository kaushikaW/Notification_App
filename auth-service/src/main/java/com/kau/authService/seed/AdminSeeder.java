package com.kau.authService.seed;

import com.kau.authService.auth.entity.Role;
import com.kau.authService.auth.entity.RoleName;
import com.kau.authService.auth.entity.User;
import com.kau.authService.auth.repository.RoleRepository;
import com.kau.authService.auth.repository.UserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.CommandLineRunner;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Component;

import java.util.Set;

@Component
@RequiredArgsConstructor
public class AdminSeeder implements CommandLineRunner {

    private final UserRepository userRepository;
    private final RoleRepository roleRepository;
    private final PasswordEncoder passwordEncoder;

    @Value("${app.admin.default-password:admin123}")
    private String defaultAdminPassword;

    @Override
    public void run(String... args) {

        if (Boolean.TRUE.equals(userRepository.existsByEmail("admin@shop.com"))) {
            return;
        }

        Role userRole = roleRepository.findByName(RoleName.ROLE_USER)
                .orElseThrow();

        Role adminRole = roleRepository.findByName(RoleName.ROLE_ADMIN)
                .orElseThrow();

        User admin = User.builder()
                .username("admin")
                .email("admin@shop.com")
                .password(passwordEncoder.encode(defaultAdminPassword))
                .enabled(true)
                .roles(Set.of(userRole, adminRole))
                .build();

        userRepository.save(admin);
        System.out.println("Admin created");
    }
}