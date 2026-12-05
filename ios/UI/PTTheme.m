#import "PTTheme.h"

@implementation PTTheme

+ (UIColor *)accent {
    return [UIColor colorWithDynamicProvider:^UIColor *(UITraitCollection *t) {
        return t.userInterfaceStyle == UIUserInterfaceStyleDark ? [UIColor colorWithRed:0.53 green:0.55 blue:1.0 alpha:1]
                                                                : [UIColor colorWithRed:0.31 green:0.29 blue:0.90 alpha:1];
    }];
}

+ (UIColor *)good { return UIColor.systemGreenColor; }
+ (UIColor *)behind { return UIColor.systemOrangeColor; }
+ (UIColor *)alarm { return UIColor.systemRedColor; }

+ (UIFont *)font:(UIFontTextStyle)style weight:(UIFontWeight)weight {
    // the style's size at the default text size, scaled by UIFontMetrics (up to twice) - so it follows the setting
    UITraitCollection *standard = [UITraitCollection traitCollectionWithPreferredContentSizeCategory:UIContentSizeCategoryLarge];
    CGFloat size = [UIFontDescriptor preferredFontDescriptorWithTextStyle:style compatibleWithTraitCollection:standard].pointSize;
    return [[UIFontMetrics metricsForTextStyle:style] scaledFontForFont:[UIFont systemFontOfSize:size weight:weight]
                                                       maximumPointSize:size * 2];
}

+ (UIImage *)symbol:(NSString *)name style:(UIFontTextStyle)style {
    return [UIImage systemImageNamed:name withConfiguration:[UIImageSymbolConfiguration configurationWithTextStyle:style]];
}

+ (UILabel *)label:(UIFontTextStyle)style weight:(UIFontWeight)weight color:(UIColor *)color {
    UILabel *l = [UILabel new];
    l.font = [self font:style weight:weight];
    l.textColor = color;
    l.numberOfLines = 0;
    l.adjustsFontForContentSizeCategory = YES;
    l.translatesAutoresizingMaskIntoConstraints = NO;
    return l;
}

@end
