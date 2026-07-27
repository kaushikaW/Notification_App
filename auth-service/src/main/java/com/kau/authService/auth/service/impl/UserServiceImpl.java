package com.kau.authService.auth.service.impl;

import com.kau.authService.auth.dto.request.CreateAdminRequest;
import com.kau.authService.auth.dto.response.MessageResponse;
import com.kau.authService.auth.dto.response.UserSummaryResponse;
import com.kau.authService.auth.entity.Role;
import com.kau.authService.auth.entity.RoleName;
import com.kau.authService.auth.entity.User;
import com.kau.authService.auth.repository.RoleRepository;
import com.kau.authService.auth.repository.UserRepository;
import com.kau.authService.auth.service.UserService;
import com.kau.authService.exception.BadRequestException;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.security.crypto.password.PasswordEncoder;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Optional;
import java.util.Set;

@Service
public class UserServiceImpl implements UserService {

    @Autowired
    private UserRepository userRepository;

    @Autowired
    private RoleRepository roleRepository;

    @Autowired
    private PasswordEncoder passwordEncoder;

    @Override
    public List<User> getAllUsers() {
        return userRepository.findAll();
    }

    @Override
    public Optional<UserSummaryResponse> getUserById(Long id) {
        return userRepository.findById(id)
                .map(this::convertToUserSummaryResponse);
    }

    public Optional<User> findById(Long id) {
        return userRepository.findById(id);
    }

    @Override
    public User getUserByUsername(String username) {
        return userRepository.findByUsername(username)
                .orElseThrow(() -> new RuntimeException("User not found"));
    }

    @Override
    public MessageResponse createAdmin(CreateAdminRequest request) {

        // validations
        if (userRepository.existsByUsername(request.getUsername())) {
            throw new BadRequestException("Username already exists");
        }

        if (userRepository.existsByEmail(request.getEmail())) {
            throw new BadRequestException("Email already exists");
        }

        // fetch roles
        Role userRole = roleRepository.findByName(RoleName.ROLE_USER)
                .orElseThrow(() -> new RuntimeException("ROLE_USER not found"));

        Role adminRole = roleRepository.findByName(RoleName.ROLE_ADMIN)
                .orElseThrow(() -> new RuntimeException("ROLE_ADMIN not found"));

        // create admin user
        User admin = User.builder()
                .username(request.getUsername())
                .email(request.getEmail())
                .password(passwordEncoder.encode(request.getPassword()))
                .enabled(true)
                .roles(Set.of(userRole, adminRole)) // admin has both roles
                .build();

        userRepository.save(admin);

        return new MessageResponse("Admin created successfully");
    }

    private UserSummaryResponse convertToUserSummaryResponse(User user) {

        UserSummaryResponse response = new UserSummaryResponse();

        response.setId(user.getId());
        response.setUsername(user.getUsername());

        return response;
    }

}