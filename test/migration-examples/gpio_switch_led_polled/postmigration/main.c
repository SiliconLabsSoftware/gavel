/***************************************************************************//**
 * @file main_gpio_conf_s2.c
 * @brief Demonstrates setting up simple input and output on GPIO
 *******************************************************************************
 * # License
 * <b>Copyright 2020 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: Zlib
 *
 * The licensor of this software is Silicon Laboratories Inc.
 *
 * This software is provided 'as-is', without any express or implied
 * warranty. In no event will the authors be held liable for any damages
 * arising from the use of this software.
 *
 * Permission is granted to anyone to use this software for any purpose,
 * including commercial applications, and to alter it and redistribute it
 * freely, subject to the following restrictions:
 *
 * 1. The origin of this software must not be misrepresented; you must not
 *    claim that you wrote the original software. If you use this software
 *    in a product, an acknowledgment in the product documentation would be
 *    appreciated but is not required.
 * 2. Altered source versions must be plainly marked as such, and must not be
 *    misrepresented as being the original software.
 * 3. This notice may not be removed or altered from any source distribution.
 *
 *******************************************************************************
 * # Evaluation Quality
 * This code has been minimally tested to ensure that it builds and is suitable 
 * as a demonstration for evaluation purposes only. This code will be maintained
 * at the sole discretion of Silicon Labs.
 ******************************************************************************/

#include "sl_hal_system_generic.h"
#include "sl_clock_manager.h"
#include "sl_device_peripheral.h"
#include "sl_hal_gpio.h"
#include "bsp.h"

/**************************************************************************//**
 * @brief  Main function
 *****************************************************************************/
int main(void)
{
  sl_hal_system_init();

  // Enable GPIO clock. Note this step is not required for EFR32xG21 devices
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_GPIO);

  // HAL uses an sl_gpio_t {port, pin} handle instead of separate port/pin args
  sl_gpio_t pb0 = { .port = BSP_GPIO_PB0_PORT, .pin = BSP_GPIO_PB0_PIN };
  sl_gpio_t led0 = { .port = BSP_GPIO_LED0_PORT, .pin = BSP_GPIO_LED0_PIN };

  // Configure Push Button 0 as input
  sl_hal_gpio_set_pin_mode(&pb0, SL_GPIO_MODE_INPUT, false);

  // Configure LED0 as a push pull for LED drive
  sl_hal_gpio_set_pin_mode(&led0, SL_GPIO_MODE_PUSH_PULL, true);

  while (1)
  {
    // Check if button is pressed - when pressed, value will be 0
    if (!sl_hal_gpio_get_pin_input(&pb0))
    {
      sl_hal_gpio_set_pin(&led0);
    }
    else
    {
      sl_hal_gpio_clear_pin(&led0);
    }
  }
}
