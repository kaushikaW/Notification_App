package com.kau.authService.auth.service;
import com.kau.authService.auth.dto.request.CreateAdminRequest;
import com.kau.authService.auth.dto.response.MessageResponse;
import com.kau.authService.auth.dto.response.UserSummaryResponse;
import com.kau.authService.auth.entity.User;

import java.util.List;
import java.util.Optional;

public interface UserService {

    List<User> getAllUsers();

    public Optional<UserSummaryResponse> getUserById(Long id);

    User getUserByUsername(String username);

    MessageResponse createAdmin(CreateAdminRequest request);

}